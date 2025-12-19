package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"log"
	"net"
	"os"
	"strings"

	"github.com/shirou/gopsutil/disk"
)

func main() {
	sockPath := flag.String("p", "/var/run/device-unique-id.sock", "sock文件路径")
	flag.Parse()
	log.Println("sockPath", *sockPath)
	os.Remove(*sockPath)
	l, err := net.Listen("unix", *sockPath)
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()
	for {
		conn, err := l.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go func(c net.Conn) {
			for {
				buf := make([]byte, 1024)
				i, err := c.Read(buf)
				if err != nil {
					log.Println(err)
					break
				}
				req := string(buf[:i])
				array := strings.Split(req, ":")
				log.Printf("req=%s\n", array)
				if len(array) != 2 {
					log.Printf("不支持的请求: %s\n", req)
					break
				}
				// 获取硬盘序列号
				diskSerialNumber := disk.GetDiskSerialNumber(array[0])
				// 获取mac地址
				var mac string
				nics, err := net.Interfaces()
				if err != nil {
					log.Println("无法获取mac地址")
				} else {
					for _, nic := range nics {
						if nic.Name == array[1] {
							mac = nic.HardwareAddr.String()
							break
						}
					}
				}
				hash := sha256.Sum256([]byte(diskSerialNumber + mac))
				result := hex.EncodeToString(hash[:])
				log.Printf("diskSerialNumber=%s, mac=%s, result=%s\n", diskSerialNumber, mac, result)
				c.Write([]byte(result))
			}
			c.Close()
		}(conn)
	}
}
