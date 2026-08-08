package confx

import "testing"

func FuzzParse(f *testing.F) {
	seeds := []string{
		"debug = true\n[server]\nhost = \"127.0.0.1\"\nport = 8080\n",
		"debug: true\nserver:\n  host: 127.0.0.1\n  port: 8080\n",
		"debug = true\nserver.host = 127.0.0.1\nserver.port = 8080\n",
		"debug = true\n[server]\nhost = 127.0.0.1\nport = 8080\n",
		"{\"debug\":true,\"server\":{\"host\":\"127.0.0.1\",\"port\":8080}}",
	}
	for _, seed := range seeds {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var cfg testConfig
		_ = parseToml(data, &cfg)
		_ = parseYaml(data, &cfg)
		_ = parseConf(data, &cfg)
		_ = parseIni(data, &cfg)
		_ = parseJson(data, &cfg)
	})
}
