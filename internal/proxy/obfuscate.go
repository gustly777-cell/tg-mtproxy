package proxy

import (
"crypto/aes"
"crypto/cipher"
"crypto/rc4"
"crypto/sha256"
"encoding/binary"
"fmt"
"strings"
)

const (
frameLen         = 64
frameOffsetFirst = 8
frameLenKey      = 32
frameLenIV       = 16
frameOffsetKey   = frameOffsetFirst + frameLenKey // 40
frameOffsetIV    = frameOffsetKey + frameLenIV    // 56 (magic starts here)
)

type obfuscatedSession struct {
encCipher cipher.Stream
decCipher cipher.Stream
dcID      int
protocol  uint32
}

func (s *obfuscatedSession) transportInitBytes() []byte {
switch s.protocol {
case 0xEFEFEFEF:
return []byte{0xEF}
case 0xEEEEEEEE:
return []byte{0xEE, 0xEE, 0xEE, 0xEE}
default:
return []byte{0xDD, 0xDD, 0xDD, 0xDD}
}
}

var validMagics = map[uint32]bool{
0xEFEFEFEF: true,
0xEEEEEEEE: true,
0xDDDDDDDD: true,
}

func newObfuscatedSession(nonce, secret []byte) (*obfuscatedSession, error) {
if len(nonce) < frameLen {
return nil, fmt.Errorf("nonce too short")
}

report := diagnoseNonce(nonce, secret)

// Try every combination and return the first that gives a valid magic.
for _, attempt := range buildAttempts(nonce, secret) {
dec := make([]byte, 64)
attempt.decCipher.XORKeyStream(dec, nonce)
for offset := 0; offset <= 60; offset += 4 {
magic := binary.LittleEndian.Uint32(dec[offset : offset+4])
if validMagics[magic] {
dcID := int(int16(binary.LittleEndian.Uint16(dec[offset+4 : offset+6])))
if dcID < 0 {
dcID = -dcID
}
if dcID < 1 || dcID > 5 {
dcID = 1
}
return &obfuscatedSession{
encCipher: attempt.encCipher,
decCipher: attempt.decCipher,
dcID:      dcID,
protocol:  magic,
}, nil
}
}
}

return nil, fmt.Errorf("no valid magic found\nDiagnostic:\n%s", report)
}

// attempt holds a pair of ciphers to try.
type attempt struct {
name      string
decCipher cipher.Stream
encCipher cipher.Stream
}

func buildAttempts(nonce, secret []byte) []attempt {
var attempts []attempt

// AES-CTR + SHA256 (alexbers/mtg v1 standard)
{
decKey := sha256Key(nonce[frameOffsetFirst:frameOffsetKey], secret)
decIV := nonce[frameOffsetKey:frameOffsetIV]
inverted := reverseClone(nonce[frameOffsetFirst:frameOffsetIV])
encKey := sha256Key(inverted[:frameLenKey], secret)
encIV := inverted[frameLenKey:]
if dc, ec := makeAESCTRPair(decKey, decIV, encKey, encIV); dc != nil {
attempts = append(attempts, attempt{"aes-ctr/sha256/std", dc, ec})
}
}

// RC4 + cycling XOR (older implementations)
{
decKey := xorSecretCycling(nonce[frameOffsetFirst:frameOffsetKey], secret)
decIV := nonce[frameOffsetKey:frameOffsetIV]
encKey := reverseClone(decKey)
encIV := reverseClone(decIV)
dc, _ := rc4.NewCipher(append(decKey, decIV...))
ec, _ := rc4.NewCipher(append(encKey, encIV...))
if dc != nil {
attempts = append(attempts, attempt{"rc4/cycling-xor/std", dc, ec})
}
}

// AES-CTR + SHA256, but only SHA256 key material without secret (simple mode)
{
decKey := sha256NoSecret(nonce[frameOffsetFirst:frameOffsetKey])
decIV := nonce[frameOffsetKey:frameOffsetIV]
inverted := reverseClone(nonce[frameOffsetFirst:frameOffsetIV])
encKey := sha256NoSecret(inverted[:frameLenKey])
encIV := inverted[frameLenKey:]
if dc, ec := makeAESCTRPair(decKey, decIV, encKey, encIV); dc != nil {
attempts = append(attempts, attempt{"aes-ctr/sha256/no-secret", dc, ec})
}
}

return attempts
}

// diagnoseNonce returns a human-readable report for all combinations tried.
func diagnoseNonce(nonce, secret []byte) string {
var sb strings.Builder
sb.WriteString(fmt.Sprintf("full nonce: %x\n", nonce))
for _, attempt := range buildAttempts(nonce, secret) {
dec := make([]byte, 64)
attempt.decCipher.XORKeyStream(dec, nonce)
sb.WriteString(fmt.Sprintf("  [%s] dec[48:64]=%x\n", attempt.name, dec[48:64]))
}
return sb.String()
}

func sha256Key(material, secret []byte) []byte {
h := sha256.New()
h.Write(material)
h.Write(secret)
return h.Sum(nil)
}

func sha256NoSecret(material []byte) []byte {
h := sha256.New()
h.Write(material)
return h.Sum(nil)
}

// xorSecretCycling XORs all 32 key bytes cycling through the 16-byte secret.
func xorSecretCycling(key, secret []byte) []byte {
out := make([]byte, len(key))
for i, b := range key {
out[i] = b ^ secret[i%len(secret)]
}
return out
}

func makeAESCTRPair(decKey, decIV, encKey, encIV []byte) (cipher.Stream, cipher.Stream) {
db, err := aes.NewCipher(decKey)
if err != nil {
return nil, nil
}
eb, err := aes.NewCipher(encKey)
if err != nil {
return nil, nil
}
return cipher.NewCTR(db, decIV), cipher.NewCTR(eb, encIV)
}

func reverseClone(b []byte) []byte {
out := make([]byte, len(b))
for i, j := 0, len(b)-1; i <= j; i, j = i+1, j-1 {
out[i], out[j] = b[j], b[i]
}
return out
}
