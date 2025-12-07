package main

import (
 "bufio"
 "encoding/json"
 "fmt"
 "log"
 "os"
 "os/signal"
 "regexp"
 "strings"

 "github.com/fsnotify/fsnotify"
)

type Account struct {
 Username string json:"username"
}

func main() {
 fileToWatch := "/root/.tsst/data.db"

 // Ensure the file exists
 if _, err := os.Stat(fileToWatch); os.IsNotExist(err) {
  log.Fatalf("❌ File does not exist: %s", fileToWatch)
 }

 watcher, err := fsnotify.NewWatcher()
 if err != nil {
  log.Fatal(err)
 }
 defer watcher.Close()

 err = watcher.Add(fileToWatch)
 if err != nil {
  log.Fatal(err)
 }

 fmt.Println("✅ Monitoring:", fileToWatch)
 fmt.Println("🛑 Press CTRL + C to stop")

 stop := make(chan os.Signal, 1)
 signal.Notify(stop, os.Interrupt)

 var lastUsername string

 go func() {
  for {
   select {
   case event := <-watcher.Events:
    if event.Op&fsnotify.Write == fsnotify.Write {
     username := extractLatestUsername(fileToWatch)
     if username != "" && username != lastUsername {
      fmt.Printf("✏️ Latest username updated: %s\n", username)
      lastUsername = username
     }
    }
   case err := <-watcher.Errors:
    fmt.Println("⚠️ Error:", err)
   }
  }
 }()

 <-stop
 fmt.Println("\n✅ Monitor stopped.")
}

// extractLatestUsername finds the last "username" in JSON blocks inside the file
func extractLatestUsername(fileName string) string {
 file, err := os.Open(fileName)
 if err != nil {
  return ""
 }
 defer file.Close()

 scanner := bufio.NewScanner(file)
 var lastUsername string

 // Regex to detect JSON blocks starting with '{' and ending with '}'
 jsonRegex := regexp.MustCompile(`\{.*\}`)

 for scanner.Scan() {
  line := scanner.Text()
  line = strings.TrimSpace(line)
  if strings.HasPrefix(line, "{") && strings.HasSuffix(line, "}") && jsonRegex.MatchString(line) {
   var acc Account
   if err := json.Unmarshal([]byte(line), &acc); err == nil && acc.Username != "" {
    lastUsername = acc.Username
   }
  }
 }

 return lastUsername
}