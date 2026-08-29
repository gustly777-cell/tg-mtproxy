package proxy

import (
	"crypto/cipher"
	"io"
	"log"
	"net"
	"sync"
	"tg-mtproxy/internal/stats"
	"time"
)

func handleConn(clientConn net.Conn, secret []byte, tracker *stats.Tracker, verbose bool) {
	defer clientConn.Close()

	if tracker.IsBanned(clientConn) {
		return
	}

	clientConn.SetDeadline(time.Now().Add(15 * time.Second))
	nonce := make([]byte, 64)
	if _, err := io.ReadFull(clientConn, nonce); err != nil {
		return
	}
	clientConn.SetDeadline(time.Time{})

	var (
		effectiveConn io.ReadWriter = clientConn
		session       *obfuscatedSession
	)

	if nonce[0] == 0x16 { // fake-TLS ClientHello
		wrapped, actualNonce, err := completeFakeTLSHandshake(clientConn, nonce, secret)
		if err != nil {
			return
		}
		effectiveConn = wrapped
		nonce = actualNonce
	}

	var err error
	session, err = newObfuscatedSession(nonce, secret)
	if err != nil {
		return
	}

	dcAddr := getDCAddr(session.dcID)
	tgConn, err := net.DialTimeout("tcp", dcAddr, 10*time.Second)
	if err != nil {
		dcAddr = getDCAddrPort80(session.dcID)
		log.Printf("DC%d :443 unreachable (%v) — trying :80", session.dcID, err)
		tgConn, err = net.DialTimeout("tcp", dcAddr, 10*time.Second)
		if err != nil {
			log.Printf("DC%d unreachable on :443 and :80 — check outbound firewall", session.dcID)
			return
		}
	}
	defer tgConn.Close()

	if _, err := tgConn.Write(session.transportInitBytes()); err != nil {
		return
	}

	entry := tracker.Register(clientConn, session.dcID)
	defer tracker.Unregister(entry)

	if verbose {
		log.Printf("%s → DC%d (%s)", clientConn.RemoteAddr(), session.dcID, dcAddr)
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		io.Copy(tgConn, cipher.StreamReader{S: session.decCipher, R: effectiveConn})
		if tc, ok := tgConn.(*net.TCPConn); ok {
			tc.CloseWrite()
		}
	}()

	go func() {
		defer wg.Done()
		io.Copy(cipher.StreamWriter{S: session.encCipher, W: effectiveConn}, tgConn)
		if tc, ok := clientConn.(*net.TCPConn); ok {
			tc.CloseWrite()
		}
	}()

	wg.Wait()
}
