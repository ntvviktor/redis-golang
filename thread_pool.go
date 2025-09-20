package main

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

type Job struct {
	conn net.Conn
}

type Worker struct {
	id      int
	jobChan chan Job
	wg      *sync.WaitGroup
}

type ConnectionManager struct {
	connections map[string]net.Conn // clientAddr -> connection
	mutex       sync.RWMutex
}

func NewConnectionManager() *ConnectionManager {
	return &ConnectionManager{
		connections: make(map[string]net.Conn),
	}
}

func (cm *ConnectionManager) GetOrSetConnection(conn net.Conn) (net.Conn, bool) {
	clientAddr := conn.RemoteAddr().String()
	
	cm.mutex.Lock()
	defer cm.mutex.Unlock()
	
	// Check if we already have a connection for this client
	if existingConn, exists := cm.connections[clientAddr]; exists {
		// Test if existing connection is still alive
		existingConn.SetReadDeadline(time.Now().Add(1 * time.Millisecond))
		_, err := existingConn.Read(make([]byte, 1))
		if err == nil {
			// Connection is alive, close the new one and return existing
			conn.Close()
			return existingConn, true
		}
		// Existing connection is dead, remove it
		delete(cm.connections, clientAddr)
		existingConn.Close()
	}
	
	// Store the new connection
	cm.connections[clientAddr] = conn
	return conn, false
}

func (cm *ConnectionManager) RemoveConnection(conn net.Conn) {
	clientAddr := conn.RemoteAddr().String()
	
	cm.mutex.Lock()
	defer cm.mutex.Unlock()
	
	delete(cm.connections, clientAddr)
}

type Pool struct {
	jobQueue  chan Job
	workers   []*Worker
	wg        sync.WaitGroup
	connMgr   *ConnectionManager
}

func NewWorker(id int, jobChan chan Job, wg *sync.WaitGroup) *Worker {
	return &Worker{
		id:      id,
		jobChan: jobChan,
		wg:      wg,
	}
}

func (w *Worker) Start(connMgr *ConnectionManager) {
	go func() {
		defer w.wg.Done()
		for job := range w.jobChan {
			handleConnection(job.conn, connMgr)
		}
	}()
}

func NewPool(numOfWorkers int) *Pool {
	return &Pool{
		jobQueue: make(chan Job),
		workers:  make([]*Worker, numOfWorkers),
		connMgr:  NewConnectionManager(),
	}
}

func (p *Pool) Start() {
	for i := 0; i < len(p.workers); i++ {
		p.wg.Add(1)
		worker := NewWorker(i, p.jobQueue, &p.wg)
		p.workers[i] = worker
		worker.Start(p.connMgr)
	}
}

func (p *Pool) AddJob(conn net.Conn) {
	// Check if we should reuse an existing connection
	actualConn, wasReused := p.connMgr.GetOrSetConnection(conn)
	if !wasReused {
		p.jobQueue <- Job{conn: actualConn}
	}
}

func handleConnection(conn net.Conn, connMgr *ConnectionManager) {
	defer func() {
		if r := recover(); r != nil {
			connMgr.RemoveConnection(conn)
			conn.Close()
		}
	}()
	
	// Set a longer read timeout for persistent connections
	conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	
	buf := make([]byte, 1000)
	fmt.Printf("Handling connection from: %s\n", conn.RemoteAddr())
	
	_, err := conn.Read(buf)
	if err != nil {
		connMgr.RemoveConnection(conn)
		conn.Close()
		return
	}
	
	// Process request and send response
	response := "HTTP/1.1 200 OK\r\nConnection: keep-alive\r\nContent-Length: 13\r\n\r\nHello World\r\n"
	_, err = conn.Write([]byte(response))
	if err != nil {
		connMgr.RemoveConnection(conn)
		conn.Close()
		return
	}
	
	// Don't close the connection - keep it alive for reuse
	// The connection will be closed when the client disconnects or times out
}

func main() {
	listener, err := net.Listen("tcp", ":3000")
	if err != nil {
		log.Fatal(err)
	}
	
	fmt.Println("Server starting on :3000 with connection pooling...")
	
	pool := NewPool(2)
	pool.Start()
	
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		pool.AddJob(conn)
	}
}