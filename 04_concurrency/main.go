package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== GO CONCURRENCY ===")
	fmt.Println("Goroutines & Channels - Điểm mạnh nhất của Go!")
	fmt.Println()

	// Uncomment từng phần để chạy
	goroutineBasics()
	channelBasics()
	bufferedChannels()
	channelDirections()
	selectStatement()
	workerPool()
	mutexExample()
	waitGroupExample()
}

// ============================================
// 1. GOROUTINES (Lightweight threads)
// ============================================
func goroutineBasics() {
	fmt.Println("📌 1. GOROUTINES")
	fmt.Println("----------------------------")

	// ❌ Node.js: single-threaded, async/await
	// async function fetchData() {
	//   const data = await fetch(url);
	// }

	// ✅ Go: goroutines = lightweight threads (có thể chạy hàng triệu)
	// Chỉ cần thêm keyword "go" trước function call

	// Goroutine đơn giản
	go sayHello("World") // Chạy concurrent

	// Goroutine với anonymous function
	go func(msg string) {
		fmt.Println("Anonymous goroutine:", msg)
	}("Hello from goroutine")

	// Main goroutine tiếp tục chạy
	fmt.Println("Main goroutine continues...")

	// ⚠️ QUAN TRỌNG: Phải đợi goroutines hoàn thành
	// Nếu main() kết thúc, tất cả goroutines bị kill
	time.Sleep(100 * time.Millisecond) // Tạm dùng sleep, sau dùng channels/WaitGroup

	fmt.Println()
}

func sayHello(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

// ============================================
// 2. CHANNELS (Communication between goroutines)
// ============================================
func channelBasics() {
	fmt.Println("📌 2. CHANNELS (Unbuffered)")
	fmt.Println("----------------------------")

	// Channel = pipe để gửi/nhận data giữa goroutines
	// "Don't communicate by sharing memory; share memory by communicating"

	// Tạo channel
	messages := make(chan string)

	// Goroutine gửi data vào channel
	go func() {
		messages <- "Hello from goroutine!" // Send
	}()

	// Main goroutine nhận data từ channel
	msg := <-messages // Receive (blocks until có data)
	fmt.Println("Received:", msg)

	// Channel với multiple values
	numbers := make(chan int)

	go func() {
		for i := 1; i <= 5; i++ {
			numbers <- i
			time.Sleep(10 * time.Millisecond)
		}
		close(numbers) // Đóng channel khi xong
	}()

	// Range over channel
	fmt.Print("Numbers: ")
	for num := range numbers {
		fmt.Printf("%d ", num)
	}
	fmt.Println()

	fmt.Println()
}

// ============================================
// 3. BUFFERED CHANNELS
// ============================================
func bufferedChannels() {
	fmt.Println("📌 3. BUFFERED CHANNELS")
	fmt.Println("----------------------------")

	// Unbuffered: sender blocks until receiver ready
	// Buffered: sender only blocks when buffer full

	// Tạo buffered channel với capacity 3
	ch := make(chan string, 3)

	// Có thể gửi mà không cần receiver sẵn sàng
	ch <- "one"
	ch <- "two"
	ch <- "three"
	// ch <- "four" // Sẽ block vì buffer đầy!

	fmt.Println("Buffer length:", len(ch))
	fmt.Println("Buffer capacity:", cap(ch))

	// Nhận values
	fmt.Println(<-ch)
	fmt.Println(<-ch)
	fmt.Println(<-ch)

	fmt.Println()
}

// ============================================
// 4. CHANNEL DIRECTIONS
// ============================================
func channelDirections() {
	fmt.Println("📌 4. CHANNEL DIRECTIONS")
	fmt.Println("----------------------------")

	// Có thể specify channel là send-only hoặc receive-only
	// Giúp code an toàn hơn

	ch := make(chan string)

	go sendOnly(ch)  // Chỉ gửi
	receiveOnly(ch)  // Chỉ nhận

	fmt.Println()
}

// chan<- = send-only channel
func sendOnly(ch chan<- string) {
	ch <- "Hello from send-only"
	// msg := <-ch // Compile error!
}

// <-chan = receive-only channel
func receiveOnly(ch <-chan string) {
	msg := <-ch
	fmt.Println("Received:", msg)
	// ch <- "test" // Compile error!
}

// ============================================
// 5. SELECT (Multiplexing channels)
// ============================================
func selectStatement() {
	fmt.Println("📌 5. SELECT STATEMENT")
	fmt.Println("----------------------------")

	// select = switch cho channels
	// Đợi multiple channels cùng lúc

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch1 <- "Channel 1"
	}()

	go func() {
		time.Sleep(30 * time.Millisecond)
		ch2 <- "Channel 2"
	}()

	// Đợi channel nào ready trước
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("Received from ch1:", msg1)
		case msg2 := <-ch2:
			fmt.Println("Received from ch2:", msg2)
		}
	}

	// Select với timeout
	ch3 := make(chan string)

	select {
	case msg := <-ch3:
		fmt.Println("Received:", msg)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("Timeout after 100ms!")
	}

	// Select với default (non-blocking)
	ch4 := make(chan string)

	select {
	case msg := <-ch4:
		fmt.Println("Received:", msg)
	default:
		fmt.Println("No message available (non-blocking)")
	}

	fmt.Println()
}

// ============================================
// 6. WORKER POOL PATTERN
// ============================================
func workerPool() {
	fmt.Println("📌 6. WORKER POOL PATTERN")
	fmt.Println("----------------------------")

	// Pattern phổ biến: nhiều workers xử lý jobs từ queue

	const numJobs = 5
	const numWorkers = 3

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// Spawn workers
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results)
	}

	// Gửi jobs
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Collect results
	for a := 1; a <= numJobs; a++ {
		result := <-results
		fmt.Printf("Result: %d\n", result)
	}

	fmt.Println()
}

func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, j)
		time.Sleep(20 * time.Millisecond) // Simulate work
		results <- j * 2
	}
}

// ============================================
// 7. MUTEX (Mutual Exclusion)
// ============================================
func mutexExample() {
	fmt.Println("📌 7. MUTEX (sync.Mutex)")
	fmt.Println("----------------------------")

	// Khi cần share memory (thay vì dùng channels)
	// Mutex = lock để prevent race conditions

	counter := SafeCounter{v: make(map[string]int)}

	var wg sync.WaitGroup

	// 1000 goroutines increment counter
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Inc("key")
		}()
	}

	wg.Wait()
	fmt.Printf("Counter value: %d (should be 1000)\n", counter.Value("key"))

	fmt.Println()
}

type SafeCounter struct {
	mu sync.Mutex
	v  map[string]int
}

func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()         // Acquire lock
	defer c.mu.Unlock() // Release lock khi function kết thúc
	c.v[key]++
}

func (c *SafeCounter) Value(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.v[key]
}

// ============================================
// 8. WAITGROUP (Đợi nhiều goroutines)
// ============================================
func waitGroupExample() {
	fmt.Println("📌 8. WAITGROUP")
	fmt.Println("----------------------------")

	// ❌ JS: Promise.all([...])
	// ✅ Go: sync.WaitGroup

	var wg sync.WaitGroup

	urls := []string{
		"https://example.com",
		"https://google.com",
		"https://github.com",
	}

	for _, url := range urls {
		wg.Add(1) // Increment counter

		go func(u string) {
			defer wg.Done() // Decrement counter khi xong

			// Simulate HTTP request
			time.Sleep(50 * time.Millisecond)
			fmt.Printf("Fetched: %s\n", u)
		}(url)
	}

	wg.Wait() // Block until counter = 0
	fmt.Println("All URLs fetched!")

	fmt.Println()
	fmt.Println("=== KEY TAKEAWAYS ===")
	fmt.Println("1. go func() - start goroutine")
	fmt.Println("2. Channels - communicate between goroutines")
	fmt.Println("3. select - multiplex channels")
	fmt.Println("4. sync.WaitGroup - wait for goroutines")
	fmt.Println("5. sync.Mutex - protect shared memory")
	fmt.Println()
	fmt.Println("🎉 HOÀN THÀNH CONCURRENCY!")
}
