package main

import (
	"fmt"
	"log"
	"os/exec"
)

const (
	Reset = "\033[0m"
	Red   = "\033[31m"
	Green = "\033[32m"
)

// CheckClusterNodesStatus checks the status of cluster nodes.
func CheckClusterNodesStatus(clusterNodes []string) {
	for _, node := range clusterNodes {
		cmd := exec.Command("ping", "-c5", "-W7", node)
		fmt.Println(cmd)
		err := cmd.Run()
		if err != nil {
			log.Printf(Red+"Node %s is DOWN"+Reset, node)
		} else {
			log.Printf(Green+"Node %s is UP"+Reset, node)
		}
	}
}

// PreTestCheck logs the status of cluster nodes before the test case starts.
func PreTestCheck(clusterNodes []string) {
	log.Println("Pre-Test Check: Verifying cluster nodes status...")
	CheckClusterNodesStatus(clusterNodes)
}

// PostTestCheck logs the status of cluster nodes after the test case ends.
func PostTestCheck(clusterNodes []string) {
	log.Println("Post-Test Check: Verifying cluster nodes status...")
	CheckClusterNodesStatus(clusterNodes)
}

// Example usage
func main() {
	clusterNodes := []string{"10.14.52.88", "192.168.1.2", "192.168.1.3"}

	// Pre-Test Check
	PreTestCheck(clusterNodes)

	// Simulate test case execution
	log.Println("Executing test case...")

	// Post-Test Check
	PostTestCheck(clusterNodes)
}
