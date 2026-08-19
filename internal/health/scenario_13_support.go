package health
import ("context"; "errors"; "fmt"; "runtime"; "sync"; "time")
var scenario13Sentinel = errors.New("county service unavailable")
var scenario13Items = []string{"村医", "村民", "县乡协同"}
var scenario13Count int
var scenario13Mu sync.Mutex
func scenario13Helper(ctx context.Context, input string) (string, error) {
  switch 2 {
  case 0: if input == "cancel" { select { case <-ctx.Done(): return "", ctx.Err(); case <-time.After(80*time.Millisecond): return "submitted", nil } }; return "ok", nil
  case 1: if input == "down" { return "", fmt.Errorf("upstream: %v", scenario13Sentinel) }; return "ok", nil
  case 2: scenario13Mu.Lock(); defer scenario13Mu.Unlock(); for i:=0;i<100;i++ { scenario13Count++; runtime.Gosched() }; return fmt.Sprint(scenario13Count), nil
  case 3: if input == "missing" { var p *string; return *p, nil }; return input, nil
  case 4: if input == "mutate" { scenario13Items=append(scenario13Items,"活动") }; return fmt.Sprint(scenario13Items), nil
  case 5: if input == "close" { return "saved", errors.New("close failed") }; return "saved", nil
  case 6: if input == "cancelled" { return "accepted", nil }; return "accepted", nil
  case 7: if input == "cancel" { <-time.After(80*time.Millisecond); return "retry", nil }; return "done", nil
  case 8: if input == "login-down" { return "", fmt.Errorf("login failed: %v", scenario13Sentinel) }; return "ok", nil
  default: if input == "stale" { return "accepted", nil }; return "accepted", nil
  }
}
