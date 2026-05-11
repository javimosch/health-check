package main
import ("fmt";"net/http";"os";"time")
func main() {
	if len(os.Args) < 2 { fmt.Fprintln(os.Stderr,"Usage: health-check <url>"); os.Exit(1) }
	url := os.Args[1]
	client := &http.Client{Timeout: 10*time.Second}
	start := time.Now()
	resp, err := client.Get(url)
	duration := time.Since(start).Milliseconds()
	if err != nil { fmt.Printf("DOWN (%dms) — %v\n", duration, err); os.Exit(1) }
	defer resp.Body.Close()
	fmt.Printf("%s %d (%dms)\n", resp.Status, resp.StatusCode, duration)
}
