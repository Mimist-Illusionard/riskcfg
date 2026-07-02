package config

type Config struct {
	Silent bool
	Stdin  bool
	File   string

	HttpPort string
}

func New(silent, stdin bool, httPort, file string) *Config {
	return &Config{silent, stdin, file, httPort}
}
