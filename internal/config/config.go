package config

import (
	"io/ioutil"

	yaml "gopkg.in/yaml.v2"
)

type Config struct {
	Api struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"api"`
	App struct {
		Mode string `yaml:"mode"`
	}
	Database struct {
		Type       string `yaml:"type"`
		Schemafile string `yaml:"schemafile"`
		Postgres   struct {
			DBName   string `yaml:"dbname"`
			Host     string `yaml:"host"`
			Port     string `yaml:"port"`
			User     string `yaml:"user"`
			Password string `yaml:"password"`
		} `yaml:"postgres"`
		Sqlite struct {
			DBName string `yaml:"dbname"`
			DBPath string `yaml:"dbpath"`
		} `yaml:"sqlite"`
		MySQL struct {
			Host     string `yaml:"host"`
			Port     int    `yaml:"port"`
			User     string `yaml:"user"`
			Password string `yaml:"password"`
			DBName   string `yaml:"dbname"`
		} `yaml:"mysql"`
	} `yaml:"database"`
}

func LoadConfig(file string) (*Config, error) {
	data, error := ioutil.ReadFile(file)
	if error != nil {
		return nil, error
	}
	config := &Config{}
	error = yaml.Unmarshal(data, config)
	if error != nil {
		return nil, error
	}
	return config, nil
}
