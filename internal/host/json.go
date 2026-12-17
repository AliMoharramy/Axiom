package host

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"unicode/utf8"
)

type jsonKind uint8

const (
	jsonNull jsonKind = iota
	jsonBool
	jsonNumber
	jsonString
	jsonArray
	jsonObject
)

type jsonValue struct {
	kind   jsonKind
	bool   bool
	number json.Number
	text   string
	array  []jsonValue
	object map[string]jsonValue
}

var errInvalidJSON = errors.New("invalid JSON input")
var errJSONLimit = errors.New("JSON nesting limit exceeded")

func parseJSON(data []byte) (jsonValue, error) {
	if !utf8.Valid(data) {
		return jsonValue{}, errInvalidJSON
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	first, err := decoder.Token()
	if err != nil {
		return jsonValue{}, errInvalidJSON
	}
	root, err := parseJSONValue(decoder, first, 0)
	if err != nil {
		return jsonValue{}, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return jsonValue{}, errInvalidJSON
	}
	return root, nil
}

func parseJSONValue(decoder *json.Decoder, token json.Token, parentDepth int) (jsonValue, error) {
	if delimiter, ok := token.(json.Delim); ok {
		switch delimiter {
		case '{':
			depth := parentDepth + 1
			if depth > maxJSONDepth {
				return jsonValue{}, errJSONLimit
			}
			object := make(map[string]jsonValue)
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return jsonValue{}, errInvalidJSON
				}
				key, ok := keyToken.(string)
				if !ok {
					return jsonValue{}, errInvalidJSON
				}
				if _, exists := object[key]; exists {
					return jsonValue{}, errInvalidJSON
				}
				valueToken, err := decoder.Token()
				if err != nil {
					return jsonValue{}, errInvalidJSON
				}
				child, err := parseJSONValue(decoder, valueToken, depth)
				if err != nil {
					return jsonValue{}, err
				}
				object[key] = child
			}
			close, err := decoder.Token()
			if err != nil || close != json.Delim('}') {
				return jsonValue{}, errInvalidJSON
			}
			return jsonValue{kind: jsonObject, object: object}, nil
		case '[':
			depth := parentDepth + 1
			if depth > maxJSONDepth {
				return jsonValue{}, errJSONLimit
			}
			array := make([]jsonValue, 0)
			for decoder.More() {
				valueToken, err := decoder.Token()
				if err != nil {
					return jsonValue{}, errInvalidJSON
				}
				child, err := parseJSONValue(decoder, valueToken, depth)
				if err != nil {
					return jsonValue{}, err
				}
				array = append(array, child)
			}
			close, err := decoder.Token()
			if err != nil || close != json.Delim(']') {
				return jsonValue{}, errInvalidJSON
			}
			return jsonValue{kind: jsonArray, array: array}, nil
		default:
			return jsonValue{}, errInvalidJSON
		}
	}
	switch value := token.(type) {
	case nil:
		return jsonValue{kind: jsonNull}, nil
	case bool:
		return jsonValue{kind: jsonBool, bool: value}, nil
	case json.Number:
		return jsonValue{kind: jsonNumber, number: value}, nil
	case string:
		return jsonValue{kind: jsonString, text: value}, nil
	default:
		return jsonValue{}, errInvalidJSON
	}
}
