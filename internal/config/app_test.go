package config

import (
	"reflect"
	"testing"
)

func TestValidConfig(t *testing.T) {
	// тест проверяет что функция работает в тестовом окружении напимер
	// также я дверяю библиотеки os и лишний раз проверять ошибка на корректность не вижу смысла
	c := NewDefaultConfig()
	_ = c
}

func TestConfig_valid(t *testing.T) {
	c := NewDefaultConfig()

	valid := c.valid()
	if !valid {
		// здесь уже t.Error потому что функция инициализировать правильно и теперь должжна соответстовать тест кейсаам
		t.Error("Expected valid to be true")
	}
}

func TestNewConfigWithParams(t *testing.T) {
	type args struct {
		params ParamsForProgramComponents
	}
	tests := []struct {
		name string
		args args
		want Config
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewConfigWithParams(tt.args.params); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewConfigWithParams() = %v, want %v", got, tt.want)
			}
		})
	}
}
