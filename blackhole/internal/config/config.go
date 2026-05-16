package config

import "time"

type Config struct {
	Port        string
	ReadTimeout time.Duration
	WriteTimeout time.Duration
}

func Load() Config {
	
}