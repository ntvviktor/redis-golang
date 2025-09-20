package server

import (
	"io"
	"log"
	"net"
	"syscall"

	"ntvviktor.com/redis-from-scratch/config"
	"ntvviktor.com/redis-from-scratch/core"
	"ntvviktor.com/redis-from-scratch/core/io_multiplex"
)

type Obj struct {
	Value interface{}
}

type Dict struct {
	dictStore        map[string]*Obj
	expiredDictStore map[string]uint64
}

func readCommand(fd int) (string, error) {
	var buf = make([]byte, 512)
	n, err := syscall.Read(fd, buf)
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", io.EOF
	}
	return string(buf[:n]), nil
}

func respond(data string, fd int) error {
	resp := []byte(data)
	resp = append(resp, "hello there too!"...)
	if _, err := syscall.Write(fd, resp); err != nil {
		return err
	}
	return nil
}

func RunIOMultiplexingServer() {
	listener, err := net.Listen(config.Protocol, config.Port)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	tcpListener, ok := listener.(*net.TCPListener)
	if !ok {
		log.Fatal("listener is not a TCPListener")
	}
	listenerFile, err := tcpListener.File()
	if err != nil {
		log.Fatal(err)
	}
	defer listenerFile.Close()

	serverFd := int(listenerFile.Fd())
	ioMultiplexer, err := io_multiplex.CreateIOMultiplexer()
	if err != nil {
		log.Fatal(err)
	}
	defer ioMultiplexer.Close()

	if err = ioMultiplexer.Monitor(io_multiplex.Event{
		Fd: serverFd,
		Op: io_multiplex.OpRead,
	}); err != nil {
		log.Fatal(err)
	}

	var events = make([]io_multiplex.Event, config.MaxConnection)
	for {
		// wait for file descriptors in the monitoring list to be ready for I/O
		// it is a blocking call.
		events, err = ioMultiplexer.Wait()
		if err != nil {
			continue
		}

		for i := 0; i < len(events); i++ {
			log.Println("File description of the current events", i, " ", events[i].Fd)
			if events[i].Fd == serverFd {
				log.Printf("new client is trying to connect")
				// set up new connection
				connFd, _, err := syscall.Accept(serverFd)
				if err != nil {
					log.Println("err", err)
					continue
				}
				log.Printf("set up a new connection")
				// ask epoll to monitor this connection
				if err = ioMultiplexer.Monitor(io_multiplex.Event{
					Fd: connFd,
					Op: io_multiplex.OpRead,
				}); err != nil {
					log.Fatal(err)
				}
			} else {
				cmd, err := readCommand(events[i].Fd)
				log.Println("command: ", cmd)
				log.Println(core.ParseCmd([]byte(cmd)))
				if err != nil {
					if err == io.EOF || err == syscall.ECONNRESET {
						log.Println("client disconnected")
						_ = syscall.Close(events[i].Fd)
						continue
					}
					log.Println("read error:", err)
					continue
				}
				if err = respond(cmd, events[i].Fd); err != nil {
					log.Println("err write:", err)
				}
			}
		}
	}
}
