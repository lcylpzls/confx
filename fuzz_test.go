package confx

import "testing"

func FuzzParse(f *testing.F) {
	f.Add([]byte("[server]\nhost = \"127.0.0.1\"\nport = 8080\n"))
	f.Add([]byte(""))
	f.Add([]byte("a = [1, 2, 3]"))

	f.Fuzz(func(t *testing.T, data []byte) {
		var cfg testConfig
		_ = Parse(data, &cfg)
	})
}
