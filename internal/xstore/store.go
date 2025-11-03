package xstore

import "context"

// Store 全局记录数据
func Store(ctx context.Context, k string, v interface{}) {
	_ = StoreOk(ctx, k, v)
}

// StoreOk 全局记录数据
func StoreOk(ctx context.Context, k string, v interface{}) bool {
	ok, _, _ := StoreOkLoadOld(ctx, k, v)
	return ok
}

// StoreLoadOld 全局记录数据并返回旧数据
func StoreLoadOld(ctx context.Context, k string, v interface{}) (interface{}, bool) {
	_, old, ok := StoreOkLoadOld(ctx, k, v)
	return old, ok
}

// StoreOkLoadOld 全局记录数据并返回旧数据
func StoreOkLoadOld(ctx context.Context, k string, v interface{}) (bool, interface{}, bool) {
	vv, ok := fromContextStoreMap(ctx)
	if !ok {
		return false, nil, false
	}
	old, ok := vv.Load(k)
	vv.Store(k, v)
	return true, old, ok
}

// Load 获取数据
func Load(ctx context.Context, k string) interface{} {
	v, _ := LoadOk(ctx, k)
	return v
}

// LoadOk 获取数据,并返回获取bool
func LoadOk(ctx context.Context, k string) (interface{}, bool) {
	vv, ok := fromContextStoreMap(ctx)
	if !ok {
		return nil, false
	}
	return vv.Load(k)
}

// LoadNotOkDefault 获取数据,并返回获取boo，如果bool为false折调用defaultFunc
func LoadNotOkDefault(ctx context.Context, k string, defaultFunc func(ctx context.Context) (interface{}, error)) (interface{}, error) {
	vv, ok := fromContextStoreMap(ctx)
	if !ok {
		return defaultFunc(ctx)
	}

	v, ok := vv.Load(k)
	if ok {
		return v, nil
	}

	nv, err := defaultFunc(ctx)
	if err != nil {
		return nil, err
	}
	vv.Store(k, nv)
	return nv, nil
}
