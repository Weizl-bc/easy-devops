package crypto

import (
	"testing"
	"time"
)

func TestEncryptDecrypt(t *testing.T) {
	key := DeriveKey("super-secret-master-key")
	plain := "p@ssw0rd-中文-秘密!"
	enc, err := EncryptString(key, plain)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	if enc == plain || enc == "" {
		t.Fatalf("expected encrypted ciphertext, got %q", enc)
	}
	dec, err := DecryptString(key, enc)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if dec != plain {
		t.Fatalf("expected %q, got %q", plain, dec)
	}
	// Empty string roundtrip
	if out, err := EncryptString(key, ""); err != nil || out != "" {
		t.Fatalf("empty encrypt failed: %q %v", out, err)
	}
}

func TestPasswordHash(t *testing.T) {
	h, err := HashPassword("myPass123")
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	if !CheckPassword(h, "myPass123") {
		t.Fatalf("expected password match")
	}
	if CheckPassword(h, "wrongPass") {
		t.Fatalf("expected password mismatch")
	}
}

func TestJWT(t *testing.T) {
	secret := DeriveKey("jwt-secret")
	tok, err := SignJWT(secret, 42, "admin", time.Hour)
	if err != nil {
		t.Fatalf("sign jwt failed: %v", err)
	}
	claims, err := VerifyJWT(secret, tok)
	if err != nil {
		t.Fatalf("verify jwt failed: %v", err)
	}
	if claims.Sub != 42 || claims.Usr != "admin" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if _, err := VerifyJWT(DeriveKey("other-secret"), tok); err == nil {
		t.Fatalf("expected signature verification failure")
	}
	expired, _ := SignJWT(secret, 1, "x", -time.Second)
	if _, err := VerifyJWT(secret, expired); err == nil {
		t.Fatalf("expected expired token rejection")
	}
}

func TestHMACAndIPWhitelist(t *testing.T) {
	body := []byte(`{"params":{"VERSION":"1.0.0"}}`)
	hexSig := ComputeHMACSHA256Hex("whsec", body)
	if !VerifyHMACSHA256("whsec", "sha256="+hexSig, body) {
		t.Fatalf("expected valid sha256= signature")
	}
	if !VerifyHMACSHA256("whsec", hexSig, body) {
		t.Fatalf("expected valid raw hex signature")
	}
	if VerifyHMACSHA256("whsec", "sha256=deadbeef", body) {
		t.Fatalf("expected invalid signature rejection")
	}
	if !MatchIPWhitelist("", "1.2.3.4:12345") {
		t.Fatalf("empty whitelist should allow all")
	}
	if !MatchIPWhitelist("10.0.0.0/8, 192.168.1.5", "10.2.3.4:8080") {
		t.Fatalf("expected CIDR match")
	}
	if !MatchIPWhitelist("10.0.0.0/8, 192.168.1.5", "192.168.1.5") {
		t.Fatalf("expected exact IP match")
	}
	if MatchIPWhitelist("10.0.0.0/8, 192.168.1.5", "172.16.0.9:443") {
		t.Fatalf("expected non-matching IP rejection")
	}
}
