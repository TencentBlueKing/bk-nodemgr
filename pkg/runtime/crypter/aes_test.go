/*
 * TencentBlueKing is pleased to support the open source community by making
 * 蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
 * Copyright (C) Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.

 * We undertake not to change the open source license (MIT license) applicable

 * to the current version of the project delivered to anyone in the future.
 */

// Package crypter ...
package crypter

import (
	"bytes"
	"crypto/aes"
	"encoding/base64"
	"testing"
)

func newTestAESCrypter(t *testing.T) Crypter {
	t.Helper()

	aes, err := NewAESCrypter([]byte("1234567890123456"))
	if err != nil {
		t.Fatal(err)
	}

	return aes
}

// TestAES_Crypter checks AES-GCM round trips for ASCII and non-ASCII plaintext.
func TestAES_Crypter(t *testing.T) {
	tests := []struct {
		name      string
		plaintext []byte
	}{
		{name: "normal", plaintext: []byte("cQtyA*3862zrGk")},
		{name: "chinese", plaintext: []byte("主机凭据")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cry := newTestAESCrypter(t)
			ciphertext, err := cry.Encrypt(tt.plaintext)
			if err != nil {
				t.Fatalf("Encrypt() error = %v", err)
			}

			decoded, err := cry.Decrypt(ciphertext)
			if err != nil {
				t.Fatalf("Decrypt() error = %v", err)
			}
			if !bytes.Equal(decoded, tt.plaintext) {
				t.Errorf("Decrypt() got = %q, want %q", decoded, tt.plaintext)
			}
		})
	}
}

// TestAES_CiphertextFormat checks the version byte and GCM envelope layout.
func TestAES_CiphertextFormat(t *testing.T) {
	cry := newTestAESCrypter(t)
	plaintext := []byte("aes-format-check")
	ciphertext, err := cry.Encrypt(plaintext)
	if err != nil {
		t.Fatal(err)
	}

	if ciphertext[0] != AESGCMVersion {
		t.Errorf("version byte = %d, want %d", ciphertext[0], AESGCMVersion)
	}
	wantLen := 1 + aesGCMNonceLen + len(plaintext) + aesGCMTagLen
	if len(ciphertext) != wantLen {
		t.Errorf("ciphertext length = %d, want %d", len(ciphertext), wantLen)
	}
}

// TestAES_RandomNonceCiphertext checks that repeated encryption uses fresh nonces.
func TestAES_RandomNonceCiphertext(t *testing.T) {
	cry := newTestAESCrypter(t)
	plaintext := []byte("random-nonce-check")
	first, err := cry.Encrypt(plaintext)
	if err != nil {
		t.Fatal(err)
	}
	second, err := cry.Encrypt(plaintext)
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(first[1:1+aesGCMNonceLen], second[1:1+aesGCMNonceLen]) {
		t.Error("encrypting the same plaintext twice produced identical nonces")
	}
	if bytes.Equal(first, second) {
		t.Error("encrypting the same plaintext twice produced identical ciphertexts")
	}
}

// TestAES_InvalidInput checks constructor, plaintext, and ciphertext boundaries.
func TestAES_InvalidInput(t *testing.T) {
	if _, err := NewAESCrypter(nil); err == nil {
		t.Error("NewAESCrypter(nil) expected error, got nil")
	}

	cry := newTestAESCrypter(t)
	if _, err := cry.Encrypt(nil); err == nil {
		t.Error("Encrypt(nil) expected error, got nil")
	}

	for _, ciphertext := range [][]byte{nil, {AESVersion}, {AESGCMVersion}, {SM4Version}, {99}} {
		if _, err := cry.Decrypt(ciphertext); err == nil {
			t.Errorf("Decrypt(%v) expected error, got nil", ciphertext)
		}
	}
}

// TestAES_LegacyCBCUnalignedCiphertext verifies malformed CBC input returns an error instead of panicking.
func TestAES_LegacyCBCUnalignedCiphertext(t *testing.T) {
	ciphertext := make([]byte, 1+16+aes.BlockSize+1)
	ciphertext[0] = AESVersion

	if _, err := newTestAESCrypter(t).Decrypt(ciphertext); err == nil {
		t.Error("Decrypt(unaligned legacy CBC) expected error, got nil")
	}
}

// TestAES_TamperedCiphertext verifies GCM authentication.
func TestAES_TamperedCiphertext(t *testing.T) {
	cry := newTestAESCrypter(t)
	ciphertext, err := cry.Encrypt([]byte("tamper-check"))
	if err != nil {
		t.Fatal(err)
	}

	ciphertext[len(ciphertext)-1] ^= 0xFF
	if _, err := cry.Decrypt(ciphertext); err == nil {
		t.Error("Decrypt(tampered) expected error, got nil")
	}
}

// TestAES_WrongKey verifies that another derived key fails GCM authentication.
func TestAES_WrongKey(t *testing.T) {
	ciphertext, err := newTestAESCrypter(t).Encrypt([]byte("wrong-key-check"))
	if err != nil {
		t.Fatal(err)
	}
	decrypter, err := NewAESCrypter([]byte("another-key-1234"))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := decrypter.Decrypt(ciphertext); err == nil {
		t.Error("Decrypt with wrong key expected error, got nil")
	}
}

// TestAES_LegacyCBCCiphertext protects decryption compatibility with the v1 envelope.
func TestAES_LegacyCBCCiphertext(t *testing.T) {
	// Generated by the v1 implementation with the default salt and test key below.
	encoded := "AXZMGcWDOYL2xkNTtW7vZ/vjiLt1P8jPDPwPWIcX3TSMUvsUuZMco2YS12futivaDw=="
	ciphertext, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}

	plaintext, err := newTestAESCrypter(t).Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt(legacy CBC) error = %v", err)
	}
	if want := []byte("legacy-cbc-credential"); !bytes.Equal(plaintext, want) {
		t.Errorf("Decrypt(legacy CBC) got = %q, want %q", plaintext, want)
	}
}
