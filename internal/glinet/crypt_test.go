package glinet

import "testing"

// Vectors generated with `openssl passwd -1|-5|-6 -salt SALT PASSWORD`.
func TestCryptMatchesOpenSSL(t *testing.T) {
	cases := []struct{ alg, salt, password, want string }{
		{"1", "xYz12345", "hunter2", "$1$xYz12345$X3rNuCtkh2oCMs7xGw7nR."},
		{"1", "xYz12345", "pässwörd with spaces & symbols #!", "$1$xYz12345$ypWMyuLyT9VLKQxMcx8xj0"},
		{"1", "xYz12345", "a-very-long-password-that-is-longer-than-sixty-four-bytes-for-sure-yes-indeed-1234567890", "$1$xYz12345$/WBreHKf7yeB5um6DCB.6/"},
		{"5", "Sgy74de/UVjMkLix", "hunter2", "$5$Sgy74de/UVjMkLix$qQeCSh94j5v8OLTKQPRe77uB5tai.Ge3N2XWHpCH6OD"},
		{"5", "Sgy74de/UVjMkLix", "pässwörd with spaces & symbols #!", "$5$Sgy74de/UVjMkLix$4d00p2lI7e07cK1jT6bgoONofCoTVqu4F3Dvu6Kc1/1"},
		{"5", "Sgy74de/UVjMkLix", "a-very-long-password-that-is-longer-than-sixty-four-bytes-for-sure-yes-indeed-1234567890", "$5$Sgy74de/UVjMkLix$3gOmyP1OXHV5eqo.ro.rmYS1cnG5anXs7J3kaRP.ve."},
		{"6", "Sgy74de/UVjMkLix", "hunter2", "$6$Sgy74de/UVjMkLix$tLajYc5.l1lcSZpvPj5QAtLRjWV7HdD51TfxFB.qMviWuQ23v8rX/t2wnHaf9/3g1zptHLSTioa0Er9GwCms6/"},
		{"6", "Sgy74de/UVjMkLix", "pässwörd with spaces & symbols #!", "$6$Sgy74de/UVjMkLix$ceuDpqU3ppk1N2O1l0IHCr5uib8EUg.v4y7SYzx6G0lJR4gEYwi0zpNSRI4E10ORVck730u6Z64rXbrMqrphy0"},
		{"6", "Sgy74de/UVjMkLix", "a-very-long-password-that-is-longer-than-sixty-four-bytes-for-sure-yes-indeed-1234567890", "$6$Sgy74de/UVjMkLix$3e5EJdZysXRGpoqmrhLFMCG0O8uPTPEk9xUDnyBKKoT7hw0E9Jkji86adDNpEu03TI8PCCegbGjIx4tgpXMn00"},
	}
	for _, tc := range cases {
		got, err := Crypt(tc.alg, tc.password, tc.salt)
		if err != nil || got != tc.want {
			t.Errorf("Crypt(%s, %q, %q) = %q, %v; want %q", tc.alg, tc.password, tc.salt, got, err, tc.want)
		}
	}
}
