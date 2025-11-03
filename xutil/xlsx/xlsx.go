package xlsx

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xutil"
	"github.com/pkg/errors"
	"github.com/xuri/excelize/v2"
	"reflect"
)

// 写浮点数，保留两位小数
func WriteFloat(f *excelize.File, sheet, axis, val string) error {
	customer := "0.00"
	style, err := f.NewStyle(&excelize.Style{
		CustomNumFmt: &customer,
	})
	if err != nil {
		return errors.WithStack(err)
	}
	err = f.SetCellStyle(sheet, axis, axis, style)
	if err != nil {
		return errors.WithStack(err)
	}
	cell, err := xutil.Str2float64(val)
	if err != nil {
		return errors.WithStack(err)
	}
	err = f.SetCellFloat(sheet, axis, cell, 2, 64)
	if err != nil {
		return errors.WithStack(err)
	}
	return nil
}

// 写行，对浮点数保留小数点后两位
func WriteSlice(f *excelize.File, sheet string, axis string, slice interface{}) error {
	col, row, err := excelize.CellNameToCoordinates(axis)
	if err != nil {
		return errors.WithStack(err)
	}

	// Make sure 'slice' is a Ptr to Slice
	v := reflect.ValueOf(slice)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Slice {
		return errors.New("pointer to slice expected")
	}
	v = v.Elem()

	for i := 0; i < v.Len(); i++ {
		cell, err := excelize.CoordinatesToCellName(col+i, row)
		// Error should never happens here. But keep checking to early detect regresions
		// if it will be introduced in future.
		if err != nil {
			return errors.WithStack(err)
		}
		// 判断float
		if val, ok := v.Index(i).Interface().(float64); ok {
			customer := "0.00"
			style, err := f.NewStyle(&excelize.Style{
				CustomNumFmt: &customer,
			})
			if err != nil {
				return errors.WithStack(err)
			}
			_ = f.SetCellStyle(sheet, cell, cell, style)
			if err := f.SetCellFloat(sheet, cell, val, 2, 64); err != nil {
				return errors.WithStack(err)
			}
			continue
		}
		if err := f.SetCellValue(sheet, cell, v.Index(i).Interface()); err != nil {
			return errors.WithStack(err)
		}
	}
	return nil
}

func NewExcelUtil(f *excelize.File, sheetName string, startRowIndex uint) *ExcelUtil {
	return &ExcelUtil{
		f:             f,
		sheetName:     sheetName,
		startRowIndex: startRowIndex,
	}
}

var excelColum = []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z"}

type ExcelUtil struct {
	f             *excelize.File
	sheetName     string
	startRowIndex uint
}

func (s *ExcelUtil) SetStartRowIndex(startRowIndex uint) {
	s.startRowIndex = startRowIndex
}
func (s *ExcelUtil) SetSheetName(sheetName string) {
	s.sheetName = sheetName
}
func (s *ExcelUtil) AddRow(values ...interface{}) {
	_ = s.AddRowE(values...)
}
func (s *ExcelUtil) AddRowE(values ...interface{}) error {
	s.startRowIndex += 1
	return s.WriteRowE(s.startRowIndex, values...)
}
func (s *ExcelUtil) WriteRow(rowIndex uint, values ...interface{}) {
	_ = s.WriteRowE(rowIndex, values...)
}
func (s *ExcelUtil) WriteRowE(rowIndex uint, values ...interface{}) error {
	for i, value := range values {
		if err := s.f.SetCellValue(s.sheetName, fmt.Sprintf("%s%d", excelColum[i], rowIndex), value); err != nil {
			return errors.WithStack(err)
		}
	}
	return nil
}
