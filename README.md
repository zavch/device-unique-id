# device-unique-id
unix socket获取设备唯一码（使用硬盘序列号和网卡mac地址生成），请求字符串格式如下：
```
<硬盘路径，如: /dev/sdc>:<网卡名称，如: eth0>:<base64编码的RSA公钥>
```