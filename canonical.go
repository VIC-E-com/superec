package superec

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"unicode/utf16"
	"unicode/utf8"
)

func Canonicalize(data []byte) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, validationError(CodeCanonical, "", "decode canonical JSON", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return nil, validationError(CodeCanonical, "", "multiple top-level JSON values", nil)
	} else if err.Error() != "EOF" {
		return nil, validationError(CodeCanonical, "", "trailing JSON data", err)
	}
	var output bytes.Buffer
	if err := writeCanonicalValue(&output, value); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func Digest(document *Document) (string, error) {
	if document == nil {
		return "", validationError(CodeCanonical, "", "document is required", nil)
	}
	data, err := json.Marshal(struct {
		*Document
		Integrity *struct{} `json:"integrity,omitempty"`
	}{Document: document})
	if err != nil {
		return "", validationError(CodeCanonical, "", "serialize document", err)
	}
	canonical, err := Canonicalize(data)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canonical)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func writeCanonicalValue(output *bytes.Buffer, value any) error {
	switch value := value.(type) {
	case nil:
		output.WriteString("null")
	case bool:
		if value {
			output.WriteString("true")
		} else {
			output.WriteString("false")
		}
	case string:
		return writeCanonicalString(output, value)
	case json.Number:
		integer := new(big.Int)
		if _, ok := integer.SetString(value.String(), 10); !ok {
			return validationError(CodeCanonical, "", fmt.Sprintf("non-integer number %q is forbidden; use a string", value), nil)
		}
		limit := new(big.Int).SetInt64(1<<53 - 1)
		if new(big.Int).Abs(new(big.Int).Set(integer)).Cmp(limit) > 0 {
			return validationError(CodeCanonical, "", fmt.Sprintf("integer %q exceeds interoperable range", value), nil)
		}
		output.WriteString(integer.String())
	case []any:
		output.WriteByte('[')
		for index, item := range value {
			if index > 0 {
				output.WriteByte(',')
			}
			if err := writeCanonicalValue(output, item); err != nil {
				return err
			}
		}
		output.WriteByte(']')
	case map[string]any:
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		sort.Slice(keys, func(i, j int) bool { return compareUTF16(keys[i], keys[j]) < 0 })
		output.WriteByte('{')
		for index, key := range keys {
			if index > 0 {
				output.WriteByte(',')
			}
			if err := writeCanonicalString(output, key); err != nil {
				return err
			}
			output.WriteByte(':')
			if err := writeCanonicalValue(output, value[key]); err != nil {
				return err
			}
		}
		output.WriteByte('}')
	default:
		return validationError(CodeCanonical, "", fmt.Sprintf("unsupported JSON value %T", value), nil)
	}
	return nil
}

func writeCanonicalString(output *bytes.Buffer, value string) error {
	if !utf8.ValidString(value) {
		return validationError(CodeEncoding, "", "canonical string is not valid UTF-8", nil)
	}
	output.WriteByte('"')
	for _, current := range value {
		switch current {
		case '"', '\\':
			output.WriteByte('\\')
			output.WriteRune(current)
		case '\b':
			output.WriteString(`\b`)
		case '\t':
			output.WriteString(`\t`)
		case '\n':
			output.WriteString(`\n`)
		case '\f':
			output.WriteString(`\f`)
		case '\r':
			output.WriteString(`\r`)
		default:
			if current < 0x20 {
				_, _ = fmt.Fprintf(output, `\u%04x`, current)
			} else {
				output.WriteRune(current)
			}
		}
	}
	output.WriteByte('"')
	return nil
}

func compareUTF16(leftValue, rightValue string) int {
	left := utf16.Encode([]rune(leftValue))
	right := utf16.Encode([]rune(rightValue))
	length := len(left)
	if len(right) < length {
		length = len(right)
	}
	for index := 0; index < length; index++ {
		if left[index] < right[index] {
			return -1
		}
		if left[index] > right[index] {
			return 1
		}
	}
	if len(left) < len(right) {
		return -1
	}
	if len(left) > len(right) {
		return 1
	}
	return 0
}

func Marshal(document *Document) ([]byte, error) {
	return marshalWith(document, encodeIndentedDocument)
}

func marshalWith(document *Document, encode func(Document) ([]byte, error)) ([]byte, error) {
	if document == nil {
		return nil, validationError(CodeEnvelope, "", "document is required", nil)
	}
	digest, err := Digest(document)
	if err != nil {
		return nil, err
	}
	copyDocument := *document
	copyDocument.Integrity = Integrity{
		Algorithm: "sha256", Canonicalization: Canonicalization,
		Scope: IntegrityScope, Digest: digest,
	}
	if err := Validate(&copyDocument); err != nil {
		return nil, err
	}
	output, err := encode(copyDocument)
	if err != nil {
		return nil, validationError(CodeJSON, "", "serialize SUPEREC document", err)
	}
	return output, nil
}

func encodeIndentedDocument(document Document) ([]byte, error) {
	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	err := encoder.Encode(document)
	return output.Bytes(), err
}

var errMultipleJSONValues = errors.New("multiple top-level JSON values")
