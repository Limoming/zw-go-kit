package xcast

import "github.com/emirpasic/gods/sets/hashset"

// StrSliceToSlice 字符串数组转interface数组
func StrSliceToSlice(i []string) []interface{} {
	arr := make([]interface{}, 0, len(i))
	for _, s := range i {
		arr = append(arr, s)
	}
	return arr
}

// StrSliceToHashSet 字符串数组转hashset
func StrSliceToHashSet(i []string) *hashset.Set {
	return hashset.New(StrSliceToSlice(i)...)
}

// StrSliceRemoveRepetition 字符串数组去重
func StrSliceRemoveRepetition(i []string) []string {
	newArr := make([]string, 0, len(i))
	old := hashset.New()
	for _, s := range i {
		if old.Size() == 0 || !old.Contains(s) {
			newArr = append(newArr, s)
			old.Add(s)
		}
	}
	return newArr
}

// Float64SliceRemoveRepetition 数组去重
func Float64SliceRemoveRepetition(i []float64) []float64 {
	newArr := make([]float64, 0, len(i))
	old := hashset.New()
	for _, s := range i {
		if old.Size() == 0 || !old.Contains(s) {
			newArr = append(newArr, s)
			old.Add(s)
		}
	}

	return newArr
}

// Float32SliceRemoveRepetition 数组去重
func Float32SliceRemoveRepetition(i []float32) []float32 {
	newArr := make([]float32, 0, len(i))
	old := hashset.New()
	for _, s := range i {
		if old.Size() == 0 || !old.Contains(s) {
			newArr = append(newArr, s)
			old.Add(s)
		}
	}

	return newArr
}

// Int32SliceRemoveRepetition 数组去重
func Int32SliceRemoveRepetition(i []int32) []int32 {
	newArr := make([]int32, 0, len(i))
	old := hashset.New()
	for _, s := range i {
		if old.Size() == 0 || !old.Contains(s) {
			newArr = append(newArr, s)
			old.Add(s)
		}
	}

	return newArr
}

// Int64SliceRemoveRepetition 数组去重
func Int64SliceRemoveRepetition(i []int64) []int64 {
	newArr := make([]int64, 0, len(i))
	old := hashset.New()
	for _, s := range i {
		if old.Size() == 0 || !old.Contains(s) {
			newArr = append(newArr, s)
			old.Add(s)
		}
	}

	return newArr
}

// IntSliceRemoveRepetition 数组去重
func IntSliceRemoveRepetition(i []int) []int {
	newArr := make([]int, 0, len(i))
	old := hashset.New()
	for _, s := range i {
		if old.Size() == 0 || !old.Contains(s) {
			newArr = append(newArr, s)
			old.Add(s)
		}
	}

	return newArr
}

func StrSliceChunk(arr []string, size int) [][]string {
	arrLen := len(arr)
	if size <= 0 || arrLen == 0 {
		return [][]string{}
	}
	if arrLen <= size {
		return [][]string{arr}
	}

	var result [][]string
	for i := 0; i < arrLen; i += size {
		end := i + size
		if end > arrLen {
			end = arrLen
		}
		result = append(result, arr[i:end])
	}
	return result
}
