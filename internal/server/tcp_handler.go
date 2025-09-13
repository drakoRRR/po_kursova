package server

import (
	"bufio"
	"fmt"
	"net"

	"github.com/drakoRRR/po_kursova/internal/index"
)

type TCPHandler struct {
	idx *index.InvertedIndex
}

func NewTCPHandler(idx *index.InvertedIndex) *TCPHandler {
	return &TCPHandler{idx: idx}
}

func (h *TCPHandler) Start(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go h.handleConnection(conn)
	}
}

func (h *TCPHandler) handleConnection(conn net.Conn) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		query := scanner.Text()
		results := h.idx.Search(query)
		resp := fmt.Sprintf("Results for '%s': %v\n", query, results)
		conn.Write([]byte(resp))
	}
}
