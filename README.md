# StalSend Go SDK

Server-side Go client for send, batch, usage, and email logs. Standard library only.

```go
client := stalsend.New(os.Getenv("STALSEND_API_KEY"))
result, err := client.Send(stalsend.Email{To:"customer@example.com", Subject:"Order update", Text:"Your order shipped."}, "")
page, err := client.EmailLogs(20, "", "", "")
```

`SendBatch` accepts 1–100 messages and supplies separate idempotency keys. For safe retries of a single send, reuse its original key. Registry module path is prepared as `github.com/stalsend/stalsend-go`; publication requires a StalSend-owned GitHub/Go module location.
