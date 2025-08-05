package main

import (
	"fmt"
	"log"
	"net"
	"sync"
)

type Job struct {
	conn net.Conn
}

type Worker struct {
	id      int
	jobChan chan Job
	wg      sync.WaitGroup
}

type Pool struct {
	jobQueue chan Job
	workers  []*Worker
	wg       sync.WaitGroup
}

func NewWorker(id int, jobChan chan Job, wg *sync.WaitGroup) *Worker {
	return &Worker{
		id:      id,
		jobChan: jobChan,
		wg:      *wg,
	}
}

func (w *Worker) Start() {
	go func() {
		defer w.wg.Done()
		for job := range w.jobChan {
			handleConnection(job.conn)
		}
	}()
}

func NewPool(numOfWorkers int) *Pool {
	return &Pool{
		jobQueue: make(chan Job),
		workers:  make([]*Worker, numOfWorkers),
	}
}

func (p *Pool) Start() {
	for i := 0; i < len(p.workers); i++ {
		p.wg.Add(1)
		worker := NewWorker(i, p.jobQueue, &p.wg)
		p.workers[i] = worker
		worker.Start()
	}
}

func (p *Pool) AddJob(conn net.Conn) {
	p.jobQueue <- Job{conn: conn}
}

func handleConnection(conn net.Conn) {
	buf := make([]byte, 1000)
	fmt.Println(conn.RemoteAddr())
	_, err := conn.Read(buf)
	if err != nil {
		log.Fatal(err)
	}

	// process request
	conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\nHello World\r\n"))
	conn.Close()
}

func main() {
	listener, err := net.Listen("tcp", ":3000")
	if err != nil {
		log.Fatal(err)
	}

	//TODO: handle one connection per client to save connection
	pool := NewPool(2)
	pool.Start()
	// conn == socket
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		// handle request concurrently
		pool.AddJob(conn)
	}
}
