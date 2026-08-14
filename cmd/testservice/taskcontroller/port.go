package taskcontroller

import (
	"errors"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

type PortManager struct {
	grpcPorts chan int
	httpPorts chan int
	usedPorts sync.Map
	mu        sync.Mutex
}

const (
	minPort          = 50000
	maxPort          = 60000
	maxRetries       = 10
	portReleaseDelay = 2 * time.Second
)

func NewPortManager() *PortManager {
	pm := &PortManager{
		grpcPorts: make(chan int, maxPort-minPort),
		httpPorts: make(chan int, maxPort-minPort),
	}

	for i := minPort; i < maxPort; i += 2 {
		pm.grpcPorts <- i
		pm.httpPorts <- i + 1
	}
	return pm
}

func isPortAvailable(port int) bool {

	addr := net.JoinHostPort("127.0.0.1", fmt.Sprintf("%d", port))
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	listener.Close()
	return true
}

func (pm *PortManager) AcquirePorts() (int, int, error) {
	var lastGrpcPort, lastHttpPort int
	var unavailablePorts []int

	for retry := 0; retry < maxRetries; retry++ {
		pm.mu.Lock()
		select {
		case grpcPort := <-pm.grpcPorts:
			httpPort := <-pm.httpPorts
			pm.mu.Unlock()

			if !isPortAvailable(grpcPort) {
				log.Printf("[PortManager] Port %d is not available (retry %d/%d), skipping...", grpcPort, retry+1, maxRetries)
				unavailablePorts = append(unavailablePorts, grpcPort, httpPort)
				lastGrpcPort, lastHttpPort = grpcPort, httpPort
				continue
			}
			if !isPortAvailable(httpPort) {
				log.Printf("[PortManager] Port %d is not available (retry %d/%d), skipping...", httpPort, retry+1, maxRetries)
				unavailablePorts = append(unavailablePorts, grpcPort, httpPort)
				lastGrpcPort, lastHttpPort = grpcPort, httpPort
				continue
			}

			pm.mu.Lock()
			pm.usedPorts.Store(grpcPort, true)
			pm.usedPorts.Store(httpPort, true)
			pm.mu.Unlock()

			if len(unavailablePorts) > 0 {
				log.Printf("[PortManager] Returning %d unavailable ports back to pool", len(unavailablePorts))
				pm.returnPortsToPool(unavailablePorts)
			}

			log.Printf("[PortManager] Successfully acquired ports: gRPC=%d, HTTP=%d (attempt %d)", grpcPort, httpPort, retry+1)
			return grpcPort, httpPort, nil
		default:
			pm.mu.Unlock()
			return 0, 0, errors.New("no available ports in pool")
		}
	}

	if len(unavailablePorts) > 0 {
		pm.returnPortsToPool(unavailablePorts)
	}

	return 0, 0, fmt.Errorf("failed to acquire available ports after %d retries, last attempted: grpc=%d, http=%d", maxRetries, lastGrpcPort, lastHttpPort)
}

func (pm *PortManager) returnPortsToPool(ports []int) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	for i := 0; i < len(ports); i += 2 {
		if i+1 < len(ports) {
			pm.grpcPorts <- ports[i]
			pm.httpPorts <- ports[i+1]
		}
	}
}

func (pm *PortManager) ReleasePorts(grpcPort, httpPort int) {

	pm.mu.Lock()
	pm.usedPorts.Delete(grpcPort)
	pm.usedPorts.Delete(httpPort)
	pm.mu.Unlock()

	log.Printf("[PortManager] Releasing ports: gRPC=%d, HTTP=%d (with %v delay)", grpcPort, httpPort, portReleaseDelay)

	go func() {
		time.Sleep(portReleaseDelay)

		if isPortAvailable(grpcPort) && isPortAvailable(httpPort) {
			pm.mu.Lock()
			pm.grpcPorts <- grpcPort
			pm.httpPorts <- httpPort
			pm.mu.Unlock()
			log.Printf("[PortManager] Ports returned to pool: gRPC=%d, HTTP=%d", grpcPort, httpPort)
		} else {

			log.Printf("[PortManager] Ports still unavailable after %v, waiting additional 3s: gRPC=%d, HTTP=%d", portReleaseDelay, grpcPort, httpPort)
			time.Sleep(3 * time.Second)
			pm.mu.Lock()
			pm.grpcPorts <- grpcPort
			pm.httpPorts <- httpPort
			pm.mu.Unlock()
			log.Printf("[PortManager] Ports forcefully returned to pool: gRPC=%d, HTTP=%d", grpcPort, httpPort)
		}
	}()
}
