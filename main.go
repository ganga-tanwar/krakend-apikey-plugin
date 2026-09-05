package main

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"fmt"

	"github.com/luraproject/lura/v2/proxy"
)

const pluginName = "apikey-validator"

// ModifierRegisterer is discovered by KrakenD when the compiled .so is loaded.
var ModifierRegisterer = registerer{}

type registerer struct{}

func (registerer) RegisterModifiers(register func(
	name string,
	modifierFactory func(map[string]interface{}) func(interface{}) (interface{}, error),
	appliesToRequest bool,
	appliesToResponse bool,
)) {
	register(pluginName, requestModifierFactory, true, false)
}

func requestModifierFactory(config map[string]interface{}) func(interface{}) (interface{}, error) {
	validator, err := newValidator(config)
	if err != nil {
		return func(interface{}) (interface{}, error) { return nil, err }
	}

	return func(input interface{}) (interface{}, error) {
		fmt.Printf("apikey-validator invoked, type=%T\n", input)
		request, ok := input.(proxy.RequestWrapper)
		if !ok {
			fmt.Printf("apikey-validator unexpected type=%T\n", input)
			return nil, errors.New("apikey-validator: unexpected request type")
		}
		if err := validator.validate(request.Headers(), request.Query()); err != nil {
			return nil, err
		}
		return request, nil
	}
}

type validator struct {
	header string
	query  string
	keys   []string
}

func newValidator(config map[string]interface{}) (validator, error) {
	result := validator{header: "X-API-Key"}
	if value, ok := config["header"].(string); ok && strings.TrimSpace(value) != "" {
		result.header = http.CanonicalHeaderKey(strings.TrimSpace(value))
	}
	if value, ok := config["query_parameter"].(string); ok {
		result.query = strings.TrimSpace(value)
	}

	if key, ok := config["api_key"].(string); ok && key != "" {
		result.keys = append(result.keys, key)
	}
	if values, ok := config["api_keys"].([]interface{}); ok {
		for _, value := range values {
			key, valid := value.(string)
			if !valid || key == "" {
				return validator{}, errors.New("apikey-validator: api_keys must contain non-empty strings")
			}
			result.keys = append(result.keys, key)
		}
	}
	if len(result.keys) == 0 {
		return validator{}, errors.New("apikey-validator: configure api_key or api_keys")
	}
	return result, nil
}

func (v validator) validate(headers map[string][]string, query url.Values) error {
	provided := ""
	if values := headers[v.header]; len(values) > 0 {
		provided = values[0]
	} else if v.query != "" {
		provided = first(query[v.query])
	}

	for _, key := range v.keys {
		if len(provided) == len(key) && subtle.ConstantTimeCompare([]byte(provided), []byte(key)) == 1 {
			return nil
		}
	}
	return unauthorizedError{}
}

func first(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

type unauthorizedError struct{}

func (unauthorizedError) Error() string   { return "invalid API key" }
func (unauthorizedError) StatusCode() int { return http.StatusUnauthorized }

func main() {}
