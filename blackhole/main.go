package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"reflect"
	"strconv"
)

type Config struct {
	Port string `env:"PORT"`
}

func getConfig() Config {
	var config Config
	v := reflect.ValueOf(&config).Elem()
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		fieldVal := v.Field(i)
		fieldType := t.Field(i)

		envKey := fieldType.Tag.Get("env")
		if envKey == "" {
			continue
		}

		envValue := os.Getenv(envKey)
		if envValue == "" {
			continue
		}

		if fieldVal.CanSet() {
			switch fieldVal.Kind() {
			case reflect.String:
				fieldVal.SetString(envValue)
			case reflect.Int:
				intValue, _ := strconv.Atoi(envValue)
				fieldVal.SetInt(int64(intValue))
			case reflect.Bool:
				boolValue, _ := strconv.ParseBool(envValue)
				fieldVal.SetBool(boolValue)
			}
		}
	}

	return config
}

func main() {
	config := getConfig()
	log.Printf("port %v", config.Port)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	http.ListenAndServe(fmt.Sprintf(":%s", config.Port), nil)
}
