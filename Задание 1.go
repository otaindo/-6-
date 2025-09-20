package main

import (
 "fmt"
 "sync"
)

var cnt int
var m sync.Mutex

func inc(w *sync.WaitGroup) {
 m.Lock()
 cnt++
 m.Unlock()
 w.Done()
}

func main() {
 var w sync.WaitGroup
 for i := 0; i < 100; i++ {
  w.Add(1)
  go inc(&w)
 }
 w.Wait()
 fmt.Println(cnt)
}
