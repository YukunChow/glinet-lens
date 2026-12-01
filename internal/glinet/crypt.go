// Package glinet implements the GL.iNet 4.x admin login (challenge → crypt → login), which yields the session
// that GL's bundled services (e.g. AdGuard Home on :3000) accept as the "Admin-Token" cookie.
package glinet

import (
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"errors"
	"hash"
	"strconv"
	"strings"
)

const cryptAlphabet = "./0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

// Crypt computes a Unix crypt(3) string for alg "1" (MD5-crypt), "5" (SHA-256-crypt) or "6" (SHA-512-crypt),
// matching `openssl passwd -1|-5|-6 -salt SALT PASSWORD`.
func Crypt(alg, password, salt string) (string, error) {
	switch alg {
	case "1":
		return md5Crypt(password, salt), nil
	case "5":
		return shaCrypt(sha256.New, 32, sha256Order, "5", password, salt), nil
	case "6":
		return shaCrypt(sha512.New, 64, sha512Order, "6", password, salt), nil
	}
	return "", errors.New("unsupported crypt algorithm $" + alg + "$")
}

func b64From24(dst *strings.Builder, b2, b1, b0 byte, n int) {
	w := uint(b2)<<16 | uint(b1)<<8 | uint(b0)
	for ; n > 0; n-- {
		dst.WriteByte(cryptAlphabet[w&0x3f])
		w >>= 6
	}
}

// --- SHA-crypt (Ulrich Drepper's specification) ---

const defaultRounds = 5000

var sha256Order = [][3]int{
	{0, 10, 20}, {21, 1, 11}, {12, 22, 2}, {3, 13, 23}, {24, 4, 14},
	{15, 25, 5}, {6, 16, 26}, {27, 7, 17}, {18, 28, 8}, {9, 19, 29},
}

var sha512Order = [][3]int{
	{0, 21, 42}, {22, 43, 1}, {44, 2, 23}, {3, 24, 45}, {25, 46, 4},
	{47, 5, 26}, {6, 27, 48}, {28, 49, 7}, {50, 8, 29}, {9, 30, 51},
	{31, 52, 10}, {53, 11, 32}, {12, 33, 54}, {34, 55, 13}, {56, 14, 35},
	{15, 36, 57}, {37, 58, 16}, {59, 17, 38}, {18, 39, 60}, {40, 61, 19},
	{62, 20, 41},
}

func shaCrypt(newHash func() hash.Hash, size int, order [][3]int, id, password, salt string) string {
	rounds := defaultRounds
	customRounds := false
	if strings.HasPrefix(salt, "rounds=") {
		if end := strings.IndexByte(salt, '$'); end > 0 {
			if n, err := strconv.Atoi(salt[len("rounds="):end]); err == nil {
				rounds = min(max(n, 1000), 999999999)
				customRounds = true
			}
			salt = salt[end+1:]
		}
	}
	if len(salt) > 16 {
		salt = salt[:16]
	}
	pw, s := []byte(password), []byte(salt)

	b := newHash()
	b.Write(pw)
	b.Write(s)
	b.Write(pw)
	digestB := b.Sum(nil)

	a := newHash()
	a.Write(pw)
	a.Write(s)
	for n := len(pw); n > 0; n -= size {
		a.Write(digestB[:min(n, size)])
	}
	for n := len(pw); n > 0; n >>= 1 {
		if n&1 != 0 {
			a.Write(digestB)
		} else {
			a.Write(pw)
		}
	}
	digestA := a.Sum(nil)

	dp := newHash()
	for range pw {
		dp.Write(pw)
	}
	pSeq := repeatTo(dp.Sum(nil), len(pw), size)

	ds := newHash()
	for i := 0; i < 16+int(digestA[0]); i++ {
		ds.Write(s)
	}
	sSeq := repeatTo(ds.Sum(nil), len(s), size)

	c := digestA
	for i := 0; i < rounds; i++ {
		h := newHash()
		if i&1 != 0 {
			h.Write(pSeq)
		} else {
			h.Write(c)
		}
		if i%3 != 0 {
			h.Write(sSeq)
		}
		if i%7 != 0 {
			h.Write(pSeq)
		}
		if i&1 != 0 {
			h.Write(c)
		} else {
			h.Write(pSeq)
		}
		c = h.Sum(nil)
	}

	var out strings.Builder
	out.WriteString("$" + id + "$")
	if customRounds {
		out.WriteString("rounds=" + strconv.Itoa(rounds) + "$")
	}
	out.WriteString(salt)
	out.WriteByte('$')
	for _, g := range order {
		b64From24(&out, c[g[0]], c[g[1]], c[g[2]], 4)
	}
	if size == 32 {
		b64From24(&out, 0, c[31], c[30], 3)
	} else {
		b64From24(&out, 0, 0, c[63], 2)
	}
	return out.String()
}

func repeatTo(digest []byte, n, size int) []byte {
	out := make([]byte, 0, n)
	for ; n >= size; n -= size {
		out = append(out, digest...)
	}
	return append(out, digest[:n]...)
}

// --- MD5-crypt ($1$) ---

func md5Crypt(password, salt string) string {
	if len(salt) > 8 {
		salt = salt[:8]
	}
	pw, s := []byte(password), []byte(salt)
	const magic = "$1$"

	alt := md5.New()
	alt.Write(pw)
	alt.Write(s)
	alt.Write(pw)
	altSum := alt.Sum(nil)

	ctx := md5.New()
	ctx.Write(pw)
	ctx.Write([]byte(magic))
	ctx.Write(s)
	for n := len(pw); n > 0; n -= 16 {
		ctx.Write(altSum[:min(n, 16)])
	}
	for n := len(pw); n > 0; n >>= 1 {
		if n&1 != 0 {
			ctx.Write([]byte{0})
		} else {
			ctx.Write(pw[:1])
		}
	}
	final := ctx.Sum(nil)

	for i := 0; i < 1000; i++ {
		h := md5.New()
		if i&1 != 0 {
			h.Write(pw)
		} else {
			h.Write(final)
		}
		if i%3 != 0 {
			h.Write(s)
		}
		if i%7 != 0 {
			h.Write(pw)
		}
		if i&1 != 0 {
			h.Write(final)
		} else {
			h.Write(pw)
		}
		final = h.Sum(nil)
	}

	var out strings.Builder
	out.WriteString(magic + salt + "$")
	for _, g := range [][3]int{{0, 6, 12}, {1, 7, 13}, {2, 8, 14}, {3, 9, 15}, {4, 10, 5}} {
		b64From24(&out, final[g[0]], final[g[1]], final[g[2]], 4)
	}
	b64From24(&out, 0, 0, final[11], 2)
	return out.String()
}
