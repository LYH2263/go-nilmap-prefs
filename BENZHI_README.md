# 偏好写入 panic

internal/prefs/store.go 的 Store.Set：命名空间 map 为 nil 时直接写入触发 panic

```bash
go build ./...
go test ./... -count=1
go vet ./...
```
