package cryptoUtil

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
)

// GetGpgOrPriKey 生成公钥
func GetGpgOrPriKey() (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privKey, err := rsa.GenerateKey(rand.Reader, 1024) // 2048 表示密钥长度
	return privKey, &privKey.PublicKey, err
}

// DeCryptRsaPassWord 解析前端传入私钥并通过共钥解密
func DeCryptRsaPassWord(privateKey *rsa.PrivateKey, pwd string) (string, error) {
	decodedData, err := base64.StdEncoding.DecodeString(pwd)
	if err != nil {
		return "", fmt.Errorf("解码base64失败: %w", err)
	}
	decryptedData, err := rsa.DecryptPKCS1v15(rand.Reader, privateKey, decodedData)
	if err != nil {
		return "", fmt.Errorf("私钥解码失败: %w", err)
	}
	encryptedStr := string(decryptedData)
	return encryptedStr, nil
}
