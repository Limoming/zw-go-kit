package xlsx

import (
	"github.com/stretchr/testify/assert"
	"github.com/xuri/excelize/v2"
	"testing"
)

func TestWriteFloat(t *testing.T) {
	f := excelize.NewFile()
	sheet := "Sheet1"
	err := WriteFloat(f, sheet, "A1", "1000.12")
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	value, err := f.GetCellValue(sheet, "A1")
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	assert.Equal(t, "1000.12", value)
}

func TestWriteSlice(t *testing.T) {
	f := excelize.NewFile()
	sheet := "Sheet1"
	row := []interface{}{
		1.00, 2.00, 3.00,
	}
	err := WriteSlice(f, sheet, "A1", &row)
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	value, err := f.GetCellValue(sheet, "C1")
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	assert.Equal(t, "3.00", value)
}
