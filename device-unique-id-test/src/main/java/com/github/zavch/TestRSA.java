package com.github.zavch;
import java.net.UnixDomainSocketAddress;
import java.nio.ByteBuffer;
import java.nio.channels.SocketChannel;
import java.security.KeyPair;
import java.security.KeyPairGenerator;
import java.util.Arrays;
import java.util.Base64;

import javax.crypto.Cipher;

public class TestRSA {
    public static void main(String[] args) throws Exception {
        String sockPath;
        if (args.length > 0) {
            sockPath = args[0];
        } else {
            sockPath = "/var/run/device-unique-id.sock";
        }
        System.out.printf("sockPath=%s\n", sockPath);
        KeyPairGenerator generator = KeyPairGenerator.getInstance("RSA");
        KeyPair keyPair = generator.generateKeyPair();
        UnixDomainSocketAddress address = UnixDomainSocketAddress.of(sockPath);
        try (SocketChannel socketChannel = SocketChannel.open(address)) {
            for (int t = 0; t < 2; t++) {
                String req;
                if (t == 0) {
                    req = String.format("%s:%s", "/dev/sdc", "eth0");
                } else {
                    req = String.format("%s:%s:%s", "/dev/sdc", "eth0",
                            Base64.getEncoder().encodeToString(keyPair.getPublic().getEncoded()));
                }
                socketChannel.write(ByteBuffer.wrap(req.getBytes()));
                ByteBuffer byteBuffer = ByteBuffer.allocate(1024);
                int i = socketChannel.read(byteBuffer);
                if (i != -1) {
                    if (t == 0) {
                        System.out.printf("""
                                请求: %s
                                设备唯一码: %s
                                """, req, new String(byteBuffer.array(), 0, i));
                    } else {
                        Cipher cipher = Cipher.getInstance("RSA");
                        cipher.init(Cipher.DECRYPT_MODE, keyPair.getPrivate());
                        String deviceUniqueId = new String(
                                cipher.doFinal(Base64.getDecoder().decode(Arrays.copyOf(byteBuffer.array(), i))));
                        System.out.printf("""
                                请求: %s
                                设备唯一码: %s
                                """, req, deviceUniqueId);
                    }
                } else {
                    System.err.println("获取失败");
                }
            }
        }
    }
}