package notifications

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json/v2"
	"math/big"
	"strings"
	"testing"
	"time"
)

func TestTheVAPIDTokenVerifies(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	header, err := vapidHeader(time.Now(), key, "https://web.push.apple.com/abc", "mailto:help@example.com")
	if err != nil {
		t.Fatal(err)
	}
	token, public, ok := strings.Cut(strings.TrimPrefix(header, "vapid t="), ", k=")
	if !ok {
		t.Fatalf("header is %q", header)
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d parts", len(parts))
	}

	raw, err := b64.DecodeString(public)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), raw)
	if err != nil {
		t.Fatal(err)
	}
	signature, err := b64.DecodeString(parts[2])
	if err != nil || len(signature) != 64 {
		t.Fatalf("signature is %d bytes (%v)", len(signature), err)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	r, s := new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])
	if !ecdsa.Verify(verifier, digest[:], r, s) {
		t.Error("the signature doesn't verify with the public key in the header")
	}

	claimsJSON, _ := b64.DecodeString(parts[1])
	var claims map[string]any
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		t.Fatal(err)
	}
	if claims["aud"] != "https://web.push.apple.com" || claims["sub"] != "mailto:help@example.com" {
		t.Errorf("claims are %v", claims)
	}
}

func TestOnlyPushServicesAreAllowed(t *testing.T) {
	for endpoint, want := range map[string]bool{
		"https://web.push.apple.com/abc":                        true,
		"https://fcm.googleapis.com/fcm/send/abc":               true,
		"https://updates.push.services.mozilla.com/wpush/v2/ab": true,
		"https://db5p.notify.windows.com/w/?token=abc":          true,
		"http://web.push.apple.com/abc":                         false,
		"https://web.push.apple.com:8443/abc":                   false,
		"https://evilpush.apple.com.example/abc":                false,
		"https://127.0.0.1/abc":                                 false,
		"https://user@fcm.googleapis.com/abc":                   false,
	} {
		if got := allowedEndpoint(endpoint); got != want {
			t.Errorf("allowedEndpoint(%q) = %v, want %v", endpoint, got, want)
		}
	}
}

// A browser can read what encrypt seals: decrypt it the way RFC 8291 says a user agent does.
func TestAPushDecryptsWithTheBrowsersKey(t *testing.T) {
	browser, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		t.Fatal(err)
	}

	body, err := encrypt([]byte(`{"title":"Node worker-2 isn't ready"}`), b64.EncodeToString(browser.PublicKey().Bytes()), b64.EncodeToString(secret))
	if err != nil {
		t.Fatal(err)
	}

	salt, keyLength := body[:16], int(body[20])
	serverKey := body[21 : 21+keyLength]
	server, err := ecdh.P256().NewPublicKey(serverKey)
	if err != nil {
		t.Fatal(err)
	}
	shared, err := browser.ECDH(server)
	if err != nil {
		t.Fatal(err)
	}
	info := append([]byte("WebPush: info\x00"), browser.PublicKey().Bytes()...)
	info = append(info, serverKey...)
	ikm, _ := hkdf.Key(sha256.New, shared, secret, string(info), 32)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	plain, err := gcm.Open(nil, nonce, body[21+keyLength:], nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(plain); got != `{"title":"Node worker-2 isn't ready"}`+"\x02" {
		t.Errorf("decrypted %q", got)
	}
}
