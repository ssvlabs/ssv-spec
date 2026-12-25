package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/ssvlabs/ssv-spec/p2p/spectest"
	comparable2 "github.com/ssvlabs/ssv-spec/types/testingutils/comparable"
)

//go:generate go run main.go

const specTestsModule = "p2p"

var testsDir string

func init() {
	specTestsDir, err := comparable2.SpecTestsDirForModule(specTestsModule)
	if err != nil {
		panic(err.Error())
	}
	testsDir = filepath.Join(specTestsDir, "tests")
}

func main() {
	clearTestsFolder()

	all := map[string]spectest.SpecTest{}
	for _, t := range spectest.AllTests {
		n := reflect.TypeOf(t).String() + "_" + t.TestName()
		if all[n] != nil {
			panic(fmt.Sprintf("duplicate test: %s\n", n))
		}
		all[n] = t
	}
	log.Printf("found %d tests\n", len(all))
	if len(all) != len(spectest.AllTests) {
		log.Fatalf("did not generate all tests\n")
	}

	for name, test := range all {
		byts, err := json.MarshalIndent(test, "", "  ")
		if err != nil {
			panic(err.Error())
		}
		name = strings.ReplaceAll(name, " ", "_")
		name = strings.ReplaceAll(name, "*", "")
		name = filepath.Join(testsDir, name)
		writeJson(name, byts)
	}

	// write large tests.json file
	byts, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		panic(err.Error())
	}
	writeJson(testsDir, byts)
}

func clearTestsFolder() {
	if err := comparable2.EnsureSpecTestsSubdir(specTestsModule, testsDir); err != nil {
		panic(err.Error())
	}
	if err := os.RemoveAll(testsDir); err != nil {
		panic(err.Error())
	}

	if err := os.MkdirAll(testsDir, 0700); err != nil {
		panic(err.Error())
	}
}

func writeJson(name string, data []byte) {
	file := name + ".json"
	log.Printf("writing spec tests json to: %s\n", file)
	if err := os.WriteFile(file, data, 0664); err != nil {
		panic(err.Error())
	}
}
