package main

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"flag"
	"log"
	"net"
	"os"
	"strings"

	"github.com/emmansun/gmsm/sm2"
	"github.com/emmansun/gmsm/sm3"
	"github.com/emmansun/gmsm/smx509"
	"github.com/shirou/gopsutil/disk"
)

func main() {
	sockPath := flag.String("p", "/var/run/device-unique-id.sock", "sock文件路径")
	encryptAlgorithm := flag.String("e", "rsa", "加密算法: rsa/sm2")
	hashAlgorithm := flag.String("a", "sha256", "hash算法: sha265/sm3")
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
				if len(array) != 2 && len(array) != 3 {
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
				var hash [sha256.Size]byte
				if *hashAlgorithm == "sm3" {
					hash = sm3.Sum([]byte(diskSerialNumber + mac))
				} else {
					hash = sha256.Sum256([]byte(diskSerialNumber + mac))
				}
				result := hex.EncodeToString(hash[:])
				log.Printf("diskSerialNumber=%s, mac=%s, result=%s\n", diskSerialNumber, mac, result)
				if len(array) == 3 {
					// 需要加密
					data, err := base64.StdEncoding.DecodeString(array[2])
					if err != nil {
						log.Println(err)
						break
					}
					var bytes []byte
					if *encryptAlgorithm == "sm2" {
						pub, err := smx509.ParsePKIXPublicKey(data)
						if err != nil {
							log.Println(err)
							break
						}
						publicKey := pub.(*ecdsa.PublicKey)
						bytes, err = sm2.Encrypt(rand.Reader, publicKey, []byte(result), nil)
					} else {
						pub, err := x509.ParsePKIXPublicKey(data)
						if err != nil {
							log.Println(err)
							break
						}
						publicKey := pub.(*rsa.PublicKey)
						bytes, err = rsa.EncryptPKCS1v15(rand.Reader, publicKey, []byte(result))
					}
					if err != nil {
						log.Println(err)
						break
					}
					result = base64.StdEncoding.EncodeToString(bytes)
					log.Printf("encrypt result=%s\n", result)
				}
				c.Write([]byte(result))
			}
			c.Close()
		}(conn)
	}
}
