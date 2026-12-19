package main

// func main() {
// 	watcher, err := fsnotify.NewWatcher()
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	defer watcher.Close()

// 	go func() {
// 		for {
// 			select {
// 			case event, ok := <-watcher.Events:
// 				if !ok {
// 					return
// 				}

// 				if event.Name == "tmp/main.js" {
// 					// this is where save is triggered, now do a diff with the prev version and track it
// 					log.Println("Changed the test file")
// 				}

// 			case err, ok := <-watcher.Errors:
// 				if !ok {
// 					return
// 				}

// 				log.Println("error: ", err)
// 			}
// 		}
// 	}()

// 	err = watcher.Add("./tmp")

// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	<-make(chan struct{})
// }

func main() {

}
