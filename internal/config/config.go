package config

type Config struct {
	TgToken string
	DBPath  string
}

func (c *Config) GetDbPath() string {
	return c.DBPath
}
