package proxy

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"net"
)

// fakeTLSConn wraps a TCP connection and strips/adds TLS Application Data record headers.
type fakeTLSConn struct {
	net.Conn
	readBuf []byte
}

func (c *fakeTLSConn) Read(p []byte) (int, error) {
	if len(c.readBuf) > 0 {
		n := copy(p, c.readBuf)
		c.readBuf = c.readBuf[n:]
		return n, nil
	}
	// Read one TLS Application Data record (0x17).
	hdr := make([]byte, 5)
	if _, err := io.ReadFull(c.Conn, hdr); err != nil {
		return 0, err
	}
	if hdr[0] != 0x17 {
		return 0, errors.New("expected TLS application data record")
	}
	recLen := int(binary.BigEndian.Uint16(hdr[3:5]))
	data := make([]byte, recLen)
	if _, err := io.ReadFull(c.Conn, data); err != nil {
		return 0, err
	}
	n := copy(p, data)
	if n < len(data) {
		c.readBuf = data[n:]
	}
	return n, nil
}

func (c *fakeTLSConn) Write(p []byte) (int, error) {
	const maxRecord = 16384
	written := 0
	for len(p) > 0 {
		chunk := p
		if len(chunk) > maxRecord {
			chunk = chunk[:maxRecord]
		}
		hdr := []byte{0x17, 0x03, 0x03, byte(len(chunk) >> 8), byte(len(chunk))}
		if _, err := c.Conn.Write(append(hdr, chunk...)); err != nil {
			return written, err
		}
		written += len(chunk)
		p = p[len(chunk):]
	}
	return written, nil
}

// completeFakeTLSHandshake finishes the fake-TLS exchange and returns the wrapped
// connection plus the 64-byte obfuscated2 nonce found inside the first app-data frame.
func completeFakeTLSHandshake(conn net.Conn, first64 []byte, secret []byte) (*fakeTLSConn, []byte, error) {
	if len(first64) < 5 {
		return nil, nil, errors.New("incomplete TLS header")
	}
	recordLen := int(binary.BigEndian.Uint16(first64[3:5]))

	// Read remainder of the TLS record beyond the first 64 bytes already in hand.
	rest := make([]byte, 0)
	if remaining := recordLen - (64 - 5); remaining > 0 {
		rest = make([]byte, remaining)
		if _, err := io.ReadFull(conn, rest); err != nil {
			return nil, nil, err
		}
	}
	fullRecord := append(first64, rest...)

	// Verify HMAC: HMAC-SHA256(secret, record with random[28:32] zeroed)[:4] == random[28:32]
	// Client random starts at offset 11 (5 record hdr + 4 handshake hdr + 2 version).
	const randomOffset = 11
	if len(fullRecord) < randomOffset+32 {
		return nil, nil, errors.New("ClientHello too short")
	}
	tag := make([]byte, 4)
	copy(tag, fullRecord[randomOffset+28:randomOffset+32])

	modified := make([]byte, len(fullRecord))
	copy(modified, fullRecord)
	copy(modified[randomOffset+28:randomOffset+32], []byte{0, 0, 0, 0})

	mac := hmac.New(sha256.New, secret)
	mac.Write(modified)
	expected := mac.Sum(nil)[:4]
	if !hmac.Equal(tag, expected) {
		return nil, nil, errors.New("fake-TLS HMAC mismatch")
	}

	// Extract session ID.
	sidOff := randomOffset + 32
	if len(fullRecord) <= sidOff {
		return nil, nil, errors.New("no session ID")
	}
	sidLen := int(fullRecord[sidOff])
	sidOff++
	if len(fullRecord) < sidOff+sidLen {
		return nil, nil, errors.New("session ID truncated")
	}
	sessionID := fullRecord[sidOff : sidOff+sidLen]

	// Send fake ServerHello + ChangeCipherSpec.
	if _, err := conn.Write(buildFakeTLSResponse(sessionID)); err != nil {
		return nil, nil, err
	}

	// Read first Application Data record which contains the obfuscated2 nonce.
	wrapped := &fakeTLSConn{Conn: conn}
	nonce := make([]byte, 64)
	if _, err := io.ReadFull(wrapped, nonce); err != nil {
		return nil, nil, err
	}

	return wrapped, nonce, nil
}

func buildFakeTLSResponse(sessionID []byte) []byte {
	serverRandom := make([]byte, 32)
	rand.Read(serverRandom)

	// ServerHello body.
	var body bytes.Buffer
	body.Write([]byte{0x03, 0x03})
	body.Write(serverRandom)
	body.WriteByte(byte(len(sessionID)))
	body.Write(sessionID)
	body.Write([]byte{0x13, 0x02}) // TLS_AES_256_GCM_SHA384
	body.WriteByte(0x00)           // no compression
	// Extensions: supported_versions = TLS 1.3
	exts := []byte{0x00, 0x2b, 0x00, 0x02, 0x03, 0x04}
	body.WriteByte(byte(len(exts) >> 8))
	body.WriteByte(byte(len(exts)))
	body.Write(exts)

	bodyBytes := body.Bytes()

	// Handshake record wrapper.
	var hs bytes.Buffer
	hs.WriteByte(0x02) // ServerHello
	hs.WriteByte(byte(len(bodyBytes) >> 16))
	hs.WriteByte(byte(len(bodyBytes) >> 8))
	hs.WriteByte(byte(len(bodyBytes)))
	hs.Write(bodyBytes)
	hsBytes := hs.Bytes()

	var out bytes.Buffer
	out.WriteByte(0x16)
	out.Write([]byte{0x03, 0x03})
	out.WriteByte(byte(len(hsBytes) >> 8))
	out.WriteByte(byte(len(hsBytes)))
	out.Write(hsBytes)
	// ChangeCipherSpec
	out.Write([]byte{0x14, 0x03, 0x03, 0x00, 0x01, 0x01})

	return out.Bytes()
}
