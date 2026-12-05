package main

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func TestRunFile(t *testing.T) {
	var output bytes.Buffer
	if err := NewInterpreter().RunFile("hello.peace", &output); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "10\n15\n"; got != want {
		t.Fatalf("RunFile output = %q, want %q", got, want)
	}
}

func TestRunLineReportsUndefinedVariables(t *testing.T) {
	err := NewInterpreter().RunLine("print missing", &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "undefined variable: missing") {
		t.Fatalf("RunLine error = %v, want undefined-variable error", err)
	}
}

func TestRunLineSupportsLargeIntegersAndTypeAnnotation(t *testing.T) {
	var output bytes.Buffer
	interpreter := NewInterpreter()
	if err := interpreter.RunLine("set x = 999999999999999999999999 : type integer", &output); err != nil {
		t.Fatal(err)
	}
	if err := interpreter.RunLine("print (+ x 1)", &output); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "1000000000000000000000000\n"; got != want {
		t.Fatalf("RunLine output = %q, want %q", got, want)
	}
}

func TestRunREPLEvaluatesEnteredStatements(t *testing.T) {
	var output, errorOutput bytes.Buffer
	input := strings.NewReader("set x = 7\nprint (+ x 5)\n:quit\n")
	if err := NewInterpreter().RunREPL(input, &output, &errorOutput); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "12\n") {
		t.Fatalf("REPL output = %q, want it to contain result 12", output.String())
	}
	if errorOutput.Len() != 0 {
		t.Fatalf("REPL error output = %q, want empty", errorOutput.String())
	}
}

func TestRunLineRejectsUnsupportedTypeAnnotation(t *testing.T) {
	err := NewInterpreter().RunLine("set x = 42 : type boolean", &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "unsupported type: boolean") {
		t.Fatalf("RunLine error = %v, want unsupported type error", err)
	}
}

func TestRunLineUsesGlobalEnvironmentAcrossStatements(t *testing.T) {
	var output bytes.Buffer
	interpreter := NewInterpreter()
	if err := interpreter.RunLine("set x = 10", &output); err != nil {
		t.Fatal(err)
	}
	if err := interpreter.RunLine("print (+ x 5)", &output); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "15\n"; got != want {
		t.Fatalf("RunLine output = %q, want %q", got, want)
	}
}

func TestRunLineSupportsReassignmentAndArithmeticOperators(t *testing.T) {
	var output bytes.Buffer
	interpreter := NewInterpreter()
	if err := interpreter.RunLine("set x = 10", &output); err != nil {
		t.Fatal(err)
	}
	if err := interpreter.RunLine("set x = 20", &output); err != nil {
		t.Fatal(err)
	}
	if err := interpreter.RunLine("print (- x 3)", &output); err != nil {
		t.Fatal(err)
	}
	if err := interpreter.RunLine("print (* x 2)", &output); err != nil {
		t.Fatal(err)
	}
	if err := interpreter.RunLine("print (/ x 4)", &output); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "17\n40\n5\n"; got != want {
		t.Fatalf("RunLine output = %q, want %q", got, want)
	}
}

func TestInterpreterEncryptsAndDecryptsStringValues(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	interpreter, err := NewInterpreterWithKey(key)
	if err != nil {
		t.Fatal(err)
	}

	for _, line := range []string{
		`set plain = "private : type integer text" : type string`,
		`set encrypted = encrypt(plain) : type string`,
		`set decrypted = decrypt(encrypted) : type string`,
	} {
		if err := interpreter.RunLine(line, &bytes.Buffer{}); err != nil {
			t.Fatalf("RunLine(%q): %v", line, err)
		}
	}

	var output bytes.Buffer
	if err := interpreter.RunLine("print encrypted", &output); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(output.String(), "peace:v1:") {
		t.Fatalf("encrypted output = %q, want versioned ciphertext", output.String())
	}
	output.Reset()
	if err := interpreter.RunLine("print decrypted", &output); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "private : type integer text\n"; got != want {
		t.Fatalf("decrypted output = %q, want %q", got, want)
	}
}

func TestInterpreterChecksStringTypesForEncryption(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	interpreter, err := NewInterpreterWithKey(key)
	if err != nil {
		t.Fatal(err)
	}

	err = interpreter.RunLine("set encrypted = encrypt(42)", &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "encrypt expects a string") {
		t.Fatalf("RunLine error = %v, want string type error", err)
	}
	if _, ok := interpreter.environment["encrypted"]; ok {
		t.Fatal("failed assignment unexpectedly created a variable")
	}

	err = interpreter.RunLine(`set text = "not an integer" : type integer`, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "has type string, want integer") {
		t.Fatalf("RunLine error = %v, want annotation type error", err)
	}
}

func TestInterpreterRequiresKeyForEncryption(t *testing.T) {
	err := NewInterpreter().RunLine(`print encrypt("secret")`, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "requires an encryption key") {
		t.Fatalf("RunLine error = %v, want missing-key error", err)
	}
}

func TestInterpreterLoadsEncryptionKeyFromEnvironment(t *testing.T) {
	t.Setenv("PEACE_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
	interpreter, err := newInterpreterFromEnvironment()
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.RunLine(`set encrypted = encrypt("secret")`, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
}

func TestInterpreterRejectsInvalidEnvironmentKey(t *testing.T) {
	t.Setenv("PEACE_ENCRYPTION_KEY", "not-base64")
	if _, err := newInterpreterFromEnvironment(); err == nil {
		t.Fatal("newInterpreterFromEnvironment() error = nil, want invalid key error")
	}
}

func TestFailedDecryptDoesNotAssignOrEchoCiphertext(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	interpreter, err := NewInterpreterWithKey(key)
	if err != nil {
		t.Fatal(err)
	}

	ciphertext := "peace:v1:%%%invalid%%%"
	err = interpreter.RunLine(`set result = decrypt("`+ciphertext+`")`, &bytes.Buffer{})
	if err == nil {
		t.Fatal("RunLine() error = nil, want decryption failure")
	}
	if strings.Contains(err.Error(), ciphertext) {
		t.Fatalf("error exposed ciphertext input: %v", err)
	}
	if _, ok := interpreter.environment["result"]; ok {
		t.Fatal("failed decryption unexpectedly assigned a value")
	}
}
