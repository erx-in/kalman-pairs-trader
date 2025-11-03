package coinbase

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func CreateBearer(keyName string, keySecret string, method string, host string, path string) (string, error) {

	block, _ := pem.Decode([]byte(keySecret))

	if block == nil {
		return "", fmt.Errorf("bad key_secret: possibly no PEM block found")
	}

	priv, err := x509.ParseECPrivateKey(block.Bytes)

	if err != nil {
		return "", fmt.Errorf("parse EC key: %w", err)
	}

	claims := jwt.MapClaims{
		"sub": keyName,
		"iss": "cdp",
		"nbf": time.Now().Unix(),
		"exp": time.Now().Add(2 * time.Minute).Unix(),
		"uri": fmt.Sprintf("%s %s%s", method, host, path),
	}

	t := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	t.Header["kid"] = keyName
	t.Header["nonce"] = fmt.Sprintf("%d", time.Now().UnixNano())

	return t.SignedString(priv)
}
