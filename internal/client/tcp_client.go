package client

import (
	"bufio"
	"fmt"
	"net"
)

func TCPClientSearch(addr string) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	fmt.Fprintln(conn, "golang")

	scanner := bufio.NewScanner(conn)
	if scanner.Scan() {
		fmt.Println("TCP Search:", scanner.Text())
	}
	return nil
}
