package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = "/.gatorconfig.json"

func getConfigFilePath() (string, error) {
	fileName, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	fileName += configFileName

	return fileName, nil
}

func Read() (Config, error) {
	fileName, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}

	fileBytes, err := os.ReadFile(fileName)
	if err != nil {
		return Config{}, err
	}

	var data Config

	if err := json.Unmarshal(fileBytes, &data); err != nil {
		return Config{}, err
	}

	return data, nil
}

func write(cfg Config) error {
	fileName, err := getConfigFilePath()
	if err != nil {
		return err
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	if err := os.WriteFile(fileName, data, os.ModePerm); err != nil {
		return err
	}

	return nil
}

func (c *Config) SetUser(name string) error {

	c.CurrentUserName = name

	if err := write(*c); err != nil {
		return err
	}

	return nil
}
