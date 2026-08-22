package config

import "flag"

type Config struct {
	Address             string
	ReadTimeoutSeconds  int
	WriteTimeoutSeconds int
}

func FromFlags() Config {
	address := flag.String("addr", ":8080", "HTTP listen address")
	read := flag.Int("read-timeout", 10, "read timeout seconds")
	write := flag.Int("write-timeout", 10, "write timeout seconds")
	flag.Parse()
	return Config{Address: *address, ReadTimeoutSeconds: *read, WriteTimeoutSeconds: *write}
}
func (c Config) Valid() bool {
	return c.Address != "" && c.ReadTimeoutSeconds > 0 && c.WriteTimeoutSeconds > 0
}
