package store_test

import (
	"os"
	"testing"

	"github.com/dmikalova/project-standards/testdb"
)

func TestMain(m *testing.M) {
	os.Exit(testdb.Main(m, testdb.Options{
		Schema: "keyforge_wordle",
		Root:   "../..",
		Env:    "KEYFORDLE_TEST_DATABASE_URL",
	}))
}
