package main

import (
	"flag"
	"fmt"
	"log"
	"sync"

	"text-media-server/rtmp"

	"github.com/panjf2000/gnet/v2"
)

type rtmpServer struct {
	gnet.BuiltinEventEngine

	eng       gnet.Engine
	addr      string
	multicore bool
	conns     sync.Map // map[gnet.Conn]*rtmp.RTMPConn
}

func (rs *rtmpServer) OnBoot(eng gnet.Engine) gnet.Action {
	rs.eng = eng
	log.Printf("RTMP server with multi-core=%t is listening on %s\n", rs.multicore, rs.addr)
	return gnet.None
}

func (rs *rtmpServer) OnOpen(c gnet.Conn) ([]byte, gnet.Action) {
	// 为每个连接创建 RTMP 连接状态
	rtmpConn := rtmp.NewRTMPConn()
	rs.conns.Store(c, rtmpConn)
	return nil, gnet.None
}

func (rs *rtmpServer) OnClose(c gnet.Conn, err error) gnet.Action {
	// 清理连接状态
	rs.conns.Delete(c)
	return gnet.None
}

func (rs *rtmpServer) OnTraffic(c gnet.Conn) gnet.Action {
	// 获取 RTMP 连接状态
	value, ok := rs.conns.Load(c)
	if !ok {
		return gnet.Close
	}
	rtmpConn := value.(*rtmp.RTMPConn)

	// 读取数据
	buf, _ := c.Next(-1)
	if len(buf) == 0 {
		return gnet.None
	}

	// 处理 RTMP 数据
	readBytes, response, err := rtmpConn.ProcessData(buf)
	if err != nil {
		log.Printf("Error processing RTMP data: %v\n", err)
		return gnet.Close
	}

	// 如果握手阶段有响应，发送响应
	if len(response) > 0 {
		_, err = c.Write(response)
		if err != nil {
			log.Printf("Error writing response: %v\n", err)
			return gnet.Close
		}
	}

	// 如果读取的字节数小于缓冲区大小，继续处理剩余数据
	if readBytes < len(buf) {
		remainingData := buf[readBytes:]
		for len(remainingData) > 0 {
			chunkReadBytes, chunkResponse, chunkErr := rtmpConn.ProcessData(remainingData)
			if chunkErr != nil {
				log.Printf("Error processing chunk: %v\n", chunkErr)
				return gnet.Close
			}
			if len(chunkResponse) > 0 {
				_, err = c.Write(chunkResponse)
				if err != nil {
					log.Printf("Error writing chunk response: %v\n", err)
					return gnet.Close
				}
			}
			if chunkReadBytes == 0 {
				break
			}
			remainingData = remainingData[chunkReadBytes:]
		}
	}

	return gnet.None
}

func main() {
	var port int
	var multicore bool

	// Example command: go run main.go --port 1935 --multicore=true
	flag.IntVar(&port, "port", 1935, "--port 1935")
	flag.BoolVar(&multicore, "multicore", false, "--multicore true")
	flag.Parse()
	server := &rtmpServer{addr: fmt.Sprintf("tcp://:%d", port), multicore: multicore}
	log.Fatal(gnet.Run(server, server.addr, gnet.WithMulticore(multicore)))
}
