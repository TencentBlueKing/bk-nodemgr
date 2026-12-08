/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on
 * an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the
 * specific language governing permissions and limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

// Package crypter provides encryption utilities based on AES-GCM mode.
package crypter

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
)

const (
	// AESDefaultSalt is the default salt used to derive the AES key.
	AESDefaultSalt = "com.example.crypto.v1"
	// AESVersion is the version of the legacy AES-CBC algorithm.
	AESVersion = 1
	// AESGCMVersion is the version of the AES-256-GCM algorithm.
	AESGCMVersion = 3

	// aesGCMNonceLen is the GCM nonce length in bytes.
	aesGCMNonceLen = 12
	// aesGCMTagLen is the GCM authentication tag length in bytes.
	aesGCMTagLen = 16
)

// AES defines the crypter instance based on AES algorithm.
type AES struct {
	block cipher.Block
	salt  []byte
	aead  cipher.AEAD
}

// Option is an option for the AES crypter.
type Option func(*AES)

// WithSalt sets the salt for the AES crypter.
func WithSalt(salt []byte) Option {
	return func(c *AES) {
		c.salt = salt
	}
}

// NewAESCrypter creates an AES-256-GCM crypter with legacy AES-CBC decryption support.
func NewAESCrypter(key []byte, opts ...Option) (Crypter, error) {
	if len(key) == 0 {
		return nil, errors.New("key cannot be empty")
	}

	crypt := &AES{
		salt: []byte(AESDefaultSalt),
	}

	for _, opt := range opts {
		opt(crypt)
	}

	// Derive a fixed-length 32-byte AES-256 key.
	derivedKey := deriveKey(key, crypt.salt)

	block, err := aes.NewCipher(derivedKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create aes-gcm: %w", err)
	}

	crypt.block = block
	crypt.aead = aead

	return crypt, nil
}

// deriveKey define key derivation function.
func deriveKey(key, salt []byte) []byte {
	// Use SHA-256 to ensure that the output key length is fixed at 32 bytes.
	h := sha256.New()
	h.Write(key)
	h.Write(salt)

	return h.Sum(nil)
}

// Encrypt encrypts the plaintext using AES-256-GCM with a random nonce.
func (crypt *AES) Encrypt(plaintext []byte) ([]byte, error) {
	if len(plaintext) == 0 {
		return nil, errors.New("plaintext cannot be empty")
	}

	nonce := make([]byte, aesGCMNonceLen)
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("failed to generate gcm nonce: %w", err)
	}

	ciphertext := crypt.aead.Seal(nil, nonce, plaintext, nil)

	// Assemble AESGCMVersion(1) + nonce(12) + ciphertext(including tag).
	result := make([]byte, 1+len(nonce)+len(ciphertext))
	result[0] = AESGCMVersion
	copy(result[1:], nonce)
	copy(result[1+len(nonce):], ciphertext)

	return result, nil
}

// Decrypt decrypts AES-GCM ciphertext and legacy AES-CBC ciphertext.
func (crypt *AES) Decrypt(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < 1 {
		return nil, errors.New("invalid ciphertext length")
	}

	switch ciphertext[0] {
	case AESVersion:
		return crypt.decryptCBC(ciphertext)
	case AESGCMVersion:
		return crypt.decryptGCM(ciphertext)
	default:
		return nil, fmt.Errorf("unsupported version: %d", ciphertext[0])
	}
}

func (crypt *AES) decryptGCM(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < 1+aesGCMNonceLen+aesGCMTagLen+1 {
		return nil, errors.New("invalid ciphertext length")
	}

	nonce := ciphertext[1 : 1+aesGCMNonceLen]
	actualCiphertext := ciphertext[1+aesGCMNonceLen:]
	plaintext, err := crypt.aead.Open(nil, nonce, actualCiphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt with aes-gcm: %w", err)
	}

	return plaintext, nil
}

func (crypt *AES) decryptCBC(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < 1+16+aes.BlockSize {
		return nil, errors.New("invalid ciphertext length")
	}

	iv := ciphertext[1:17]
	actualCiphertext := ciphertext[17:]
	if len(actualCiphertext)%aes.BlockSize != 0 {
		return nil, errors.New("invalid ciphertext length")
	}

	mode := cipher.NewCBCDecrypter(crypt.block, iv)
	plaintext := make([]byte, len(actualCiphertext))
	mode.CryptBlocks(plaintext, actualCiphertext)

	unpaddedPlaintext, err := pkcs7Unpad(plaintext)
	if err != nil {
		return nil, fmt.Errorf("failed to unpad: %w", err)
	}

	return unpaddedPlaintext, nil
}

// PKCS7 unpadding.
func pkcs7Unpad(data []byte) ([]byte, error) {
	length := len(data)
	if length == 0 {
		return nil, errors.New("invalid padding size")
	}

	padding := int(data[length-1])
	if padding > length {
		return nil, errors.New("invalid padding size")
	}

	return data[:length-padding], nil
}
