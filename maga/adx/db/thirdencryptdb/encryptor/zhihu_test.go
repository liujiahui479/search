package encryptor

import (
	"encoding/base64"
	"testing"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewZhihuEncrypt(t *testing.T) {
	tests := []struct {
		name   string
		config *ThirdKeyConfig
		want   *ZhihuEncrypt
	}{
		{
			name: "valid config",
			config: &ThirdKeyConfig{
				EKey: "eZ0l5lMeLk2QunmP",
				IKey: "eZ0l5lMeLk2QunmP",
			},
			want: &ZhihuEncrypt{
				eKey: byteconv.StringToBytes("eZ0l5lMeLk2QunmP"),
				iKey: byteconv.StringToBytes("eZ0l5lMeLk2QunmP"),
			},
		},
		{
			name: "empty keys",
			config: &ThirdKeyConfig{
				EKey: "",
				IKey: "",
			},
			want: &ZhihuEncrypt{
				eKey: byteconv.StringToBytes(""),
				iKey: byteconv.StringToBytes(""),
			},
		},
		{
			name: "partial empty keys",
			config: &ThirdKeyConfig{
				EKey: "test_e_key",
				IKey: "",
			},
			want: &ZhihuEncrypt{
				eKey: byteconv.StringToBytes("test_e_key"),
				iKey: byteconv.StringToBytes(""),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NewZhihuEncrypt(tt.config)
			zhihuEncrypt, ok := result.(*ZhihuEncrypt)
			require.True(t, ok, "returned object should be *ZhihuEncrypt")

			assert.Equal(t, tt.want.eKey, zhihuEncrypt.eKey)
			assert.Equal(t, tt.want.iKey, zhihuEncrypt.iKey)
		})
	}
}

func TestZhihuEncrypt_xorBytes(t *testing.T) {
	zhihu := &ZhihuEncrypt{
		eKey: []byte("test_key"),
		iKey: []byte("test_key"),
	}

	tests := []struct {
		name     string
		origData []byte
		pubkey   []byte
		want     []byte
	}{
		{
			name:     "simple xor",
			origData: []byte{0x01, 0x02, 0x03, 0x04},
			pubkey:   []byte{0xFF, 0xFE},
			want:     []byte{0xFE, 0xFC, 0xFC, 0xFA},
		},
		{
			name:     "empty original data",
			origData: []byte{},
			pubkey:   []byte{0xFF, 0xFE},
			want:     []byte{},
		},
		{
			name:     "single byte",
			origData: []byte{0x55},
			pubkey:   []byte{0xAA},
			want:     []byte{0xFF},
		},
		{
			name:     "longer data than key",
			origData: []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06},
			pubkey:   []byte{0xFF, 0xFE},
			want:     []byte{0xFE, 0xFC, 0xFC, 0xFA, 0xFA, 0xF8},
		},
		{
			name:     "same length",
			origData: []byte{0x11, 0x22},
			pubkey:   []byte{0x33, 0x44},
			want:     []byte{0x22, 0x66},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := zhihu.xorBytes(tt.origData, tt.pubkey)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestZhihuEncrypt_ThirdEncryptPrice(t *testing.T) {
	zhihu := &ZhihuEncrypt{
		eKey: []byte("test_encryption_key_123456789"),
		iKey: []byte("test_integrity_key_987654321"),
	}

	tests := []struct {
		name  string
		price int64
	}{
		{
			name:  "positive price",
			price: 12345,
		},
		{
			name:  "zero price",
			price: 0,
		},
		{
			name:  "negative price",
			price: -100,
		},
		{
			name:  "large price",
			price: 9223372036854775807,
		},
		{
			name:  "minimum int64",
			price: -9223372036854775808,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := zhihu.ThirdEncryptPrice(tt.price)

			assert.NotEmpty(t, result)
			decoded, err := base64.URLEncoding.DecodeString(result)
			require.NoError(t, err, "result should be valid base64")

			expectedLength := ivLength + priceLength + crcLength
			assert.Len(t, decoded, expectedLength, "decoded result should have correct length")

			result2 := zhihu.ThirdEncryptPrice(tt.price)
			assert.NotEqual(t, result, result2, "consecutive calls should generate different results due to random IV")
		})
	}
}

func TestZhihuEncrypt_ThirdEncryptPrice_Consistency(t *testing.T) {

	config := &ThirdKeyConfig{
		EKey: "test_encryption_key_123456789",
		IKey: "test_integrity_key_987654321",
	}

	zhihu1 := NewZhihuEncrypt(config).(*ZhihuEncrypt)
	zhihu2 := NewZhihuEncrypt(config).(*ZhihuEncrypt)

	price := int64(12345)

	result1 := zhihu1.ThirdEncryptPrice(price)
	result2 := zhihu2.ThirdEncryptPrice(price)

	decoded1, err1 := base64.URLEncoding.DecodeString(result1)
	decoded2, err2 := base64.URLEncoding.DecodeString(result2)

	assert.NoError(t, err1)
	assert.NoError(t, err2)
	assert.Len(t, decoded1, ivLength+priceLength+crcLength)
	assert.Len(t, decoded2, ivLength+priceLength+crcLength)

	assert.NotEqual(t, result1, result2)
}

func TestZhihuEncrypt_Interface(t *testing.T) {

	config := &ThirdKeyConfig{
		EKey: "test_key",
		IKey: "test_key",
	}

	var encryptor ThirdEncryptor = NewZhihuEncrypt(config)
	result := encryptor.ThirdEncryptPrice(12345)
	assert.NotEmpty(t, result)
}

func TestZhihuEncrypt_EdgeCases(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {

		assert.Panics(t, func() {
			NewZhihuEncrypt(nil)
		})
	})

	t.Run("very short keys", func(t *testing.T) {
		config := &ThirdKeyConfig{
			EKey: "a",
			IKey: "b",
		}

		zhihu := NewZhihuEncrypt(config).(*ZhihuEncrypt)
		result := zhihu.ThirdEncryptPrice(12345)

		assert.NotEmpty(t, result)
		decoded, err := base64.URLEncoding.DecodeString(result)
		assert.NoError(t, err)
		assert.Len(t, decoded, ivLength+priceLength+crcLength)
	})
}

func BenchmarkZhihuEncrypt_ThirdEncryptPrice(b *testing.B) {
	config := &ThirdKeyConfig{
		EKey: "test_encryption_key_123456789",
		IKey: "test_integrity_key_987654321",
	}

	zhihu := NewZhihuEncrypt(config).(*ZhihuEncrypt)
	price := int64(12345)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		zhihu.ThirdEncryptPrice(price)
	}
}

func BenchmarkZhihuEncrypt_xorBytes(b *testing.B) {
	zhihu := &ZhihuEncrypt{
		eKey: []byte("test_key"),
		iKey: []byte("test_key"),
	}

	origData := make([]byte, 1024)
	pubkey := []byte("test_encryption_key")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		zhihu.xorBytes(origData, pubkey)
	}
}

func TestZhihuEncrypt_InternalStructure(t *testing.T) {
	zhihu := &ZhihuEncrypt{
		eKey: []byte("test_encryption_key"),
		iKey: []byte("test_integrity_key"),
	}

	price := int64(12345)
	result := zhihu.ThirdEncryptPrice(price)

	decoded, err := base64.URLEncoding.DecodeString(result)
	require.NoError(t, err)

	iv := decoded[:ivLength]
	encryptedPrice := decoded[ivLength : ivLength+priceLength]
	signature := decoded[ivLength+priceLength:]

	assert.Len(t, iv, ivLength)
	assert.Len(t, encryptedPrice, priceLength)
	assert.Len(t, signature, crcLength)

	allZeros := make([]byte, ivLength)
	assert.NotEqual(t, allZeros, iv, "IV should not be all zeros")
}

func TestZhihuEncrypt_EncryptWithCustomKeys(t *testing.T) {
	tests := []struct {
		name     string
		eKey     string
		iKey     string
		price    int64
		expected string
	}{
		{
			name:  "standard keys with positive price",
			eKey:  "eZ0l5lMeLk2QunmP",
			iKey:  "eZ0l5lMeLk2QunmP",
			price: 12345,
		},
		{
			name:  "standard keys with zero price",
			eKey:  "eZ0l5lMeLk2QunmP",
			iKey:  "eZ0l5lMeLk2QunmP",
			price: 0,
		},
		{
			name:  "standard keys with negative price",
			eKey:  "eZ0l5lMeLk2QunmP",
			iKey:  "eZ0l5lMeLk2QunmP",
			price: -100,
		},
		{
			name:  "different keys",
			eKey:  "myEncryptionKey123",
			iKey:  "myIntegrityKey456",
			price: 99999,
		},
		{
			name:  "short keys",
			eKey:  "abc",
			iKey:  "def",
			price: 1000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			config := &ThirdKeyConfig{
				EKey: tt.eKey,
				IKey: tt.iKey,
			}

			encryptor := NewZhihuEncrypt(config).(*ZhihuEncrypt)

			result := encryptor.ThirdEncryptPrice(tt.price)

			assert.NotEmpty(t, result, "encrypted result should not be empty")

			decoded, err := base64.URLEncoding.DecodeString(result)
			require.NoError(t, err, "result should be valid base64")

			expectedLength := ivLength + priceLength + crcLength
			assert.Len(t, decoded, expectedLength, "decoded result should have correct length")

			t.Logf("EKey: %s", tt.eKey)
			t.Logf("IKey: %s", tt.iKey)
			t.Logf("Original Price: %d", tt.price)
			t.Logf("Encrypted Result: %s", result)
			t.Logf("Result Length: %d bytes", len(decoded))

			result2 := encryptor.ThirdEncryptPrice(tt.price)
			assert.NotEqual(t, result, result2, "consecutive encryptions should produce different results")
		})
	}
}

func TestZhihuEncrypt_EncryptAndAnalyze(t *testing.T) {
	eKey := "eZ0l5lMeLk2QunmP"
	iKey := "eZ0l5lMeLk2QunmP"
	price := int64(12345)

	config := &ThirdKeyConfig{
		EKey: eKey,
		IKey: iKey,
	}

	encryptor := NewZhihuEncrypt(config).(*ZhihuEncrypt)
	result := encryptor.ThirdEncryptPrice(price)

	decoded, err := base64.URLEncoding.DecodeString(result)
	require.NoError(t, err)

	iv := decoded[:ivLength]
	encryptedPrice := decoded[ivLength : ivLength+priceLength]
	signature := decoded[ivLength+priceLength:]

	t.Logf("=== Encryption Analysis ===")
	t.Logf("EKey: %s", eKey)
	t.Logf("IKey: %s", iKey)
	t.Logf("Original Price: %d", price)
	t.Logf("Encrypted Result: %s", result)
	t.Logf("Total Length: %d bytes", len(decoded))
	t.Logf("IV (16 bytes): %x", iv)
	t.Logf("Encrypted Price (8 bytes): %x", encryptedPrice)
	t.Logf("Signature (4 bytes): %x", signature)

	assert.Len(t, iv, ivLength, "IV should be 16 bytes")
	assert.Len(t, encryptedPrice, priceLength, "Encrypted price should be 8 bytes")
	assert.Len(t, signature, crcLength, "Signature should be 4 bytes")
}

func HelperEncryptPrice(eKey, iKey string, price int64) (string, error) {
	config := &ThirdKeyConfig{
		EKey: eKey,
		IKey: iKey,
	}

	encryptor := NewZhihuEncrypt(config).(*ZhihuEncrypt)
	result := encryptor.ThirdEncryptPrice(price)

	_, err := base64.URLEncoding.DecodeString(result)
	if err != nil {
		return "", err
	}

	return result, nil
}

func TestHelperEncryptPrice(t *testing.T) {
	testCases := []struct {
		eKey  string
		iKey  string
		price int64
	}{
		{"eZ0l5lMeLk2QunmP", "eZ0l5lMeLk2QunmP", 12345},
		{"testKey123", "testKey456", 0},
		{"shortKey", "anotherKey", -100},
	}

	for _, tc := range testCases {
		result, err := HelperEncryptPrice(tc.eKey, tc.iKey, tc.price)
		require.NoError(t, err, "encryption should succeed")
		assert.NotEmpty(t, result, "result should not be empty")

		t.Logf("EKey: %s, IKey: %s, Price: %d => Result: %s",
			tc.eKey, tc.iKey, tc.price, result)
	}
}
