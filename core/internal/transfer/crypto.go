package transfer

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"unicode/utf8"
)

const (
	header          = "HNBACKUP\x01"
	frameSize       = 256 << 10
	MaxBackup int64 = 320 << 20
)

var ErrUnlock = errors.New("wrong password or incomplete backup")

func key(password string, salt []byte) (cipher.AEAD, error) {
	if utf8.RuneCountInString(password) < 8 || len(password) > 512 {
		return nil, errors.New("use a password of 8 to 128 characters")
	}
	k, err := pbkdf2.Key(sha256.New, password, salt, 600000, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// A fresh salt derives a per-file key. Each frame has a random nonce and
// authenticated position. A final authenticated empty frame is mandatory.
func seal(dst io.Writer, src io.Reader, password string) error {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	a, err := key(password, salt)
	if err != nil {
		return err
	}
	if _, err = dst.Write(append([]byte(header), salt...)); err != nil {
		return err
	}
	buf := make([]byte, frameSize)
	for i := uint32(0); ; i++ {
		n, err := io.ReadFull(src, buf)
		if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
			return err
		}
		info := binary.BigEndian.AppendUint32(nil, i)
		info = binary.BigEndian.AppendUint32(info, uint32(n))
		frame := a.Seal(nil, nil, buf[:n], info)
		if _, err = dst.Write(info[4:]); err != nil {
			return err
		}
		if _, err = dst.Write(frame); err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
	}
}

func unseal(dst io.Writer, src io.Reader, password string) error {
	h := make([]byte, len(header)+16)
	if _, err := io.ReadFull(src, h); err != nil || !bytes.Equal(h[:len(header)], []byte(header)) {
		return ErrUnlock
	}
	a, err := key(password, h[len(header):])
	if err != nil {
		return ErrUnlock
	}
	buf := make([]byte, frameSize+a.Overhead())
	for i := uint32(0); ; i++ {
		var n uint32
		if binary.Read(src, binary.BigEndian, &n) != nil || n > frameSize {
			return ErrUnlock
		}
		info := binary.BigEndian.AppendUint32(nil, i)
		info = binary.BigEndian.AppendUint32(info, n)
		frame := buf[:int(n)+a.Overhead()]
		if _, err = io.ReadFull(src, frame); err != nil {
			return ErrUnlock
		}
		plain, err := a.Open(frame[:0], nil, frame, info)
		if err != nil {
			return ErrUnlock
		}
		if n == 0 {
			if _, err = io.ReadFull(src, buf[:1]); err != io.EOF {
				return ErrUnlock
			}
			return nil
		}
		if _, err = dst.Write(plain); err != nil {
			return err
		}
	}
}
