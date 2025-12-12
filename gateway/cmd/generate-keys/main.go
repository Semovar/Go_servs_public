package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// Создаем директорию для ключей
	keyDir := "../../config"
	if err := os.MkdirAll(keyDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create directory: %v\n", err)
		os.Exit(1)
	}

	// Генерируем RSA ключ (2048 бит)
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to generate private key: %v\n", err)
		os.Exit(1)
	}

	// Сохраняем приватный ключ
	privateKeyPath := filepath.Join(keyDir, "jwt-private.pem")
	privateKeyFile, err := os.Create(privateKeyPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create private key file: %v\n", err)
		os.Exit(1)
	}
	defer privateKeyFile.Close()

	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}

	if err := pem.Encode(privateKeyFile, privateKeyPEM); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to encode private key: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Private key created: %s\n", privateKeyPath)

	// Сохраняем публичный ключ
	publicKeyPath := filepath.Join(keyDir, "jwt-public.pem")
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to marshal public key: %v\n", err)
		os.Exit(1)
	}

	publicKeyFile, err := os.Create(publicKeyPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create public key file: %v\n", err)
		os.Exit(1)
	}
	defer publicKeyFile.Close()

	publicKeyPEM := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	}

	if err := pem.Encode(publicKeyFile, publicKeyPEM); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to encode public key: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Public key created: %s\n", publicKeyPath)
	fmt.Printf("JWT keys generated successfully!\n")
}

