package config

type Config struct {
	Silent bool
	Stdin  bool
	File   string

	HttpPort string
	GrpcPort string
}

func New(silent, stdin bool, httPort, gRPCPort, file string) *Config {
	return &Config{silent, stdin, file, httPort, gRPCPort}
}
