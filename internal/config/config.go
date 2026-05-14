package config

import (
	"os"
	"fmt"
	"path/filepath"
	"encoding/json"
)

const configFileName = ".gatorconfig.json"

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	
	if err != nil {
		return "", err
	}
	
	path := filepath.Join(homeDir, configFileName)
	return path, nil
}

func write(c *Config) error {
	fmt.Println("Writing to file...")	
	path, err := getConfigFilePath()
	
	if err != nil {
		return err
	}
	
	marshalledData, err := json.Marshal(c)
	
	if err != nil {
		return err
	}
	
	err = os.WriteFile(path, marshalledData, 0644)
	
	if err != nil {
		return err
	}
	
	return nil
}


type Config struct {
	DBUrl string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func (c *Config) SetUser(username string) error {
	c.CurrentUserName = username
	return write(c)
}

func Read() (Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return Config{}, err
	}
	path := filepath.Join(homeDir, configFileName)
	dat, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	
	config := Config{}
	
	err = json.Unmarshal(dat, &config)
	if err != nil {
		return Config{}, err
	}
	
	return config, nil
}
