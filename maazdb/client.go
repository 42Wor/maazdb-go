package maazdb

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type MaazDB struct {
	conn      net.Conn
	reqChan   chan Packet
	pending   sync.Map // map[uint16]chan interface{} (string or error)
	nextReqID uint32
	closeOnce sync.Once
	done      chan struct{}
}

// Connect establishes a secure TLS 1.3 connection and performs the HMAC-SHA256 handshake.
func Connect(host string, port uint16, user, password string) (*MaazDB, error) {
	addr := fmt.Sprintf("%s:%d", host, port)

	// 1. Create Raw TCP Socket
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	rawConn, err := dialer.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("connection failed: %w", err)
	}

	// Feature: Disable Nagle's algorithm for low latency
	if tcpConn, ok := rawConn.(*net.TCPConn); ok {
		tcpConn.SetNoDelay(true)
	}

	// 2. Upgrade to TLS (InsecureSkipVerify for self-signed dev certs)
	tlsConfig := &tls.Config{InsecureSkipVerify: true}
	conn := tls.Client(rawConn, tlsConfig)

	// 3. Read CHALLENGE_REQ
	pkt, err := readPacket(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to read challenge: %w", err)
	}
	if pkt.Type != PacketChallengeReq {
		conn.Close()
		return nil, errors.New("expected Challenge Request")
	}

	// 4. Compute HMAC-SHA256 Signature
	mac := hmac.New(sha256.New, []byte(password))
	mac.Write(pkt.Payload)
	signatureHex := hex.EncodeToString(mac.Sum(nil))

	// 5. Send CHALLENGE_RESP
	payloadStr := fmt.Sprintf("%s\x00%s\x00%s\x00%s", user, password, DriverSig, signatureHex)
	err = writePacket(conn, Packet{
		Type:    PacketChallengeResp,
		Flags:   FlagNone,
		ReqID:   0,
		Payload: []byte(payloadStr),
	})
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to send challenge response: %w", err)
	}

	// 6. Read AUTH_OK or AUTH_ERR
	authRes, err := readPacket(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to read auth response: %w", err)
	}

	if authRes.Type == PacketAuthErr {
		conn.Close()
		return nil, fmt.Errorf("authentication failed: %s", string(authRes.Payload))
	} else if authRes.Type != PacketAuthOk {
		conn.Close()
		return nil, fmt.Errorf("unexpected auth response type: %d", authRes.Type)
	}

	db := &MaazDB{
		conn:      conn,
		reqChan:   make(chan Packet, 100),
		nextReqID: 1,
		done:      make(chan struct{}),
	}

	// Start multiplexing goroutines
	go db.writeLoop()
	go db.readLoop()

	return db, nil
}

// Query sends a SQL statement asynchronously and waits for the specific response.
func (db *MaazDB) Query(sql string) (string, error) {
	reqID := uint16(atomic.AddUint32(&db.nextReqID, 1) % 65536)
	if reqID == 0 {
		reqID = 1 // Avoid 0
	}

	// Feature: 0-RTT Safe Flight Auto-Tagging
	flags := FlagNone
	upperSQL := strings.ToUpper(strings.TrimSpace(sql))
	if strings.HasPrefix(upperSQL, "SELECT") || strings.HasPrefix(upperSQL, "SHOW") || strings.HasPrefix(upperSQL, "DESC") {
		flags |= FlagEarlyData
	}

	resChan := make(chan interface{}, 1)
	db.pending.Store(reqID, resChan)

	// Cleanup if we exit early
	defer db.pending.Delete(reqID)

	select {
	case db.reqChan <- Packet{Type: PacketQuery, Flags: flags, ReqID: reqID, Payload: []byte(sql)}:
	case <-db.done:
		return "", errors.New("connection closed")
	}

	// Wait for response with 30s timeout
	select {
	case res := <-resChan:
		switch v := res.(type) {
		case string:
			return v, nil
		case error:
			return "", v
		default:
			return "", errors.New("unknown response type")
		}
	case <-time.After(30 * time.Second):
		return "", errors.New("query timed out")
	case <-db.done:
		return "", errors.New("connection closed")
	}
}

// Close gracefully shuts down the connection and background routines.
func (db *MaazDB) Close() {
	db.closeOnce.Do(func() {
		close(db.done)
		db.conn.Close()
		
		// Reject all pending queries
		db.pending.Range(func(key, value interface{}) bool {
			ch := value.(chan interface{})
			ch <- errors.New("connection closed")
			return true
		})
	})
}

// --- Internal Multiplexing Loops ---

func (db *MaazDB) writeLoop() {
	for {
		select {
		case pkt := <-db.reqChan:
			if err := writePacket(db.conn, pkt); err != nil {
				db.Close()
				return
			}
		case <-db.done:
			return
		}
	}
}

func (db *MaazDB) readLoop() {
	defer db.Close()
	for {
		pkt, err := readPacket(db.conn)
		if err != nil {
			return
		}

		if ch, ok := db.pending.Load(pkt.ReqID); ok {
			resChan := ch.(chan interface{})
			switch pkt.Type {
			case PacketMsg, PacketData:
				resChan <- string(pkt.Payload)
			case PacketAuthErr:
				resChan <- fmt.Errorf("server error: %s", string(pkt.Payload))
			default:
				resChan <- fmt.Errorf("unknown packet type: %d", pkt.Type)
			}
		}
	}
}

// --- Binary Protocol Helpers ---

func writePacket(w io.Writer, pkt Packet) error {
	header := make([]byte, 8)
	header[0] = pkt.Type
	header[1] = pkt.Flags
	binary.BigEndian.PutUint16(header[2:4], pkt.ReqID)
	binary.BigEndian.PutUint32(header[4:8], uint32(len(pkt.Payload)))

	if _, err := w.Write(header); err != nil {
		return err
	}
	if len(pkt.Payload) > 0 {
		if _, err := w.Write(pkt.Payload); err != nil {
			return err
		}
	}
	return nil
}

func readPacket(r io.Reader) (Packet, error) {
	header := make([]byte, 8)
	if _, err := io.ReadFull(r, header); err != nil {
		return Packet{}, err
	}

	typ := header[0]
	flags := header[1]
	reqID := binary.BigEndian.Uint16(header[2:4])
	length := binary.BigEndian.Uint32(header[4:8])

	if length > 10*1024*1024 {
		return Packet{}, errors.New("packet exceeds 10MB limit")
	}

	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return Packet{}, err
		}
	}

	return Packet{Type: typ, Flags: flags, ReqID: reqID, Payload: payload}, nil
}
