package cryptoUtil

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	privKey, pubKey, err := GetGpgOrPriKey()
	if err != nil {
		t.Fatal(err)
	}
	pubBytes, err := x509.MarshalPKIXPublicKey(pubKey)
	if err != nil {
		t.Fatal(err)
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})
	block, _ := pem.Decode(pubPEM)
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	const pwd = "P@ssw0rd-密码"
	encrypted, err := rsa.EncryptPKCS1v15(rand.Reader, pub.(*rsa.PublicKey), []byte(pwd))
	if err != nil {
		t.Fatal(err)
	}
	got, err := DeCryptRsaPassWord(privKey, base64.StdEncoding.EncodeToString(encrypted))
	if err != nil || got != pwd {
		t.Fatalf("decrypt mismatch: %q %v", got, err)
	}
	if _, err = DeCryptRsaPassWord(privKey, "not-base64-$$"); err == nil {
		t.Fatal("invalid cipher should fail")
	}
}
