package master

import (
	"testing"

	"github.com/tamaco489/ghost-node-go/tools/sqlgen/internal/schema"
	"github.com/tamaco489/ghost-node-go/tools/sqlgen/internal/source"
	"github.com/tamaco489/ghost-node-go/tools/sqlgen/internal/testutil"
)

func testData(t *testing.T) schema.Dataset {
	t.Helper()
	data, _, err := source.Read(testutil.MasterDir)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
