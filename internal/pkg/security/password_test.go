package security

import (
	"bytes"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestPBKDF2SHA256MatchesStdlibAndVectors(t *testing.T) {
	// Standard PBKDF2-HMAC-SHA256 test vectors (RFC 7914 / Go crypto/pbkdf2)
	cases := []struct {
		pass   string
		salt   string
		iter   int
		keyLen int
		hexDK  string
	}{
		{"password", "salt", 1, 32, "120fb6cffcf8b32c43e7225256c4f837a86548c92ccc35480805987cb70be17b"},
		{"password", "salt", 2, 32, "ae4d0c95af6b46d32d0adff928f06dd02a303f8ef3c251dfd6e2d85a95474c43"},
		{"password", "salt", 4096, 32, "c5e478d59288c841aa530db6845c4c8d962893a001ce4e11a4963873aa98134a"},
		{"passwordPASSWORDpassword", "saltSALTsaltSALTsaltSALTsaltSALTsalt", 4096, 40, "348c89dbcbd32b2f32d814b8116e84cf2b17347ebc1800181c4e2a1fb8dd53e1c635518c7dac47e9"},
	}
	for _, tc := range cases {
		got := PBKDF2SHA256([]byte(tc.pass), []byte(tc.salt), tc.iter, tc.keyLen)
		want, err := hex.DecodeString(tc.hexDK)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("PBKDF2SHA256(%q, %q, %d, %d) = %x, want %x", tc.pass, tc.salt, tc.iter, tc.keyLen, got, want)
		}
		std, err := pbkdf2.Key(sha256.New, tc.pass, []byte(tc.salt), tc.iter, tc.keyLen)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, std) {
			t.Fatalf("mismatch vs stdlib crypto/pbkdf2: got=%x std=%x", got, std)
		}
	}

	h := HashPassword("Fruit2026!")
	if !VerifyPassword("Fruit2026!", h) {
		t.Fatal("VerifyPassword failed on freshly hashed password")
	}
	if VerifyPassword("wrong", h) {
		t.Fatal("VerifyPassword accepted wrong password")
	}
}
