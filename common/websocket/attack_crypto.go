package websocket

// 攻击词库落盘加密：AES-256-GCM。
// 打包时词库明文被加密为 *.enc；服务端读取时在内存解密，界面显示无感。
// 密钥不整段存放：拆成两半异或拼合，再经 SHA-256 派生，增大静态提取难度。
// 文件头不使用固定明文 magic，改为从派生密钥取前 4 字节，避免常量比较成为逆向路标。

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var encKeyPartA = []byte{0x1c, 0x2c, 0x7f, 0xd5, 0x59, 0x7d, 0xae, 0x04, 0xa0, 0x62, 0xe0, 0x60, 0x8f, 0xb0, 0xcc, 0xf1, 0xc3, 0x9f, 0x78, 0xd5, 0x9c, 0xef, 0x25, 0x16, 0x0c, 0x64, 0xc1, 0x95, 0x07, 0x90, 0xa6, 0xea}

var encKeyPartB = []byte{0xa5, 0xd0, 0x3b, 0x5c, 0x58, 0x8a, 0x87, 0xbf, 0x0e, 0x68, 0x34, 0xa8, 0xfb, 0x65, 0x45, 0x73, 0x2c, 0x20, 0x80, 0x7d, 0x81, 0x1b, 0x0a, 0x9c, 0x72, 0xd2, 0x55, 0x9c, 0x8f, 0x57, 0x4f, 0x51}

func attackDictKey() []byte {
	x := make([]byte, len(encKeyPartA))
	for i := range x {
		x[i] = encKeyPartA[i] ^ encKeyPartB[i]
	}
	k := sha256.Sum256(x)
	return k[:]
}

// encMagic 从派生密钥取前 4 字节作为文件头，不再是固定明文常量。
func encMagic() []byte {
	k := attackDictKey()
	return k[:4]
}

func attackDictGCM() (cipher.AEAD, error) {
	block, err := aes.NewCipher(attackDictKey())
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// decryptDict 解密 .enc 内容（派生magic + nonce + ciphertext）
func decryptDict(data []byte) ([]byte, bool) {
	magic := encMagic()
	if len(data) < len(magic)+12+16 || !bytes.Equal(data[:4], magic) {
		return nil, false
	}
	gcm, err := attackDictGCM()
	if err != nil {
		return nil, false
	}
	plain, err := gcm.Open(nil, data[4:16], data[16:], nil)
	if err != nil {
		return nil, false
	}
	return plain, true
}

// encryptDict 加密为 .enc 内容
func encryptDict(plain []byte) ([]byte, bool) {
	gcm, err := attackDictGCM()
	if err != nil {
		return nil, false
	}
	nonce := make([]byte, 12)
	if _, err := rand.Read(nonce); err != nil {
		return nil, false
	}
	magic := encMagic()
	out := make([]byte, 0, len(magic)+12+len(plain)+16)
	out = append(out, magic...)
	out = append(out, nonce...)
	out = gcm.Seal(out, nonce, plain, nil)
	return out, true
}

// encReadFile 读取词库文件：优先 path+".enc" 密文，失败回退明文
func encReadFile(path string) ([]byte, error) {
	if raw, err := os.ReadFile(path + ".enc"); err == nil {
		if plain, ok := decryptDict(raw); ok {
			return plain, nil
		}
	}
	return os.ReadFile(path)
}

// encWriteFile 写词库文件：词库处于加密态（存在 strategy_map.json.enc）时写密文，否则明文
func encWriteFile(path string, data []byte, perm os.FileMode) error {
	if isDictEncrypted() {
		if enc, ok := encryptDict(data); ok {
			return os.WriteFile(path+".enc", enc, perm)
		}
		return errors.New("encrypt failed")
	}
	return os.WriteFile(path, data, perm)
}

var dictEncOnce sync.Once
var dictEncFlag bool

// isDictEncrypted 判断词库是否为加密态
func isDictEncrypted() bool {
	dictEncOnce.Do(func() {
		_, err := os.Stat(filepath.Join(attackEngineRoot(), "utils", "strategy_map.json.enc"))
		dictEncFlag = err == nil
	})
	return dictEncFlag
}

// encStripEncPath 归一化：去掉 .enc 后缀，返回真实逻辑路径
func encStripEncPath(p string) string {
	return strings.TrimSuffix(p, ".enc")
}
