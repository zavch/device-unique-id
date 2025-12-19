import java.io.IOException;
import java.net.SocketAddress;
import java.net.UnixDomainSocketAddress;
import java.nio.ByteBuffer;
import java.nio.channels.SocketChannel;

public class Test {
    public static void main(String[] args) throws Exception {
        String sockPath;
        if (args.length > 0) {
            sockPath = args[0];
        } else {
            sockPath = "/var/run/device-unique-id.sock";
        }
        System.out.printf("sockPath=%s\n", sockPath);
        UnixDomainSocketAddress address = UnixDomainSocketAddress.of(sockPath);
        try (SocketChannel socketChannel = SocketChannel.open(address)) {
            String req = String.format("%s:%s", "/dev/sdc", "eth0");
            socketChannel.write(ByteBuffer.wrap(req.getBytes()));
            ByteBuffer byteBuffer = ByteBuffer.allocate(1024);
            int i = socketChannel.read(byteBuffer);
            System.out.println(new String(byteBuffer.array(), 0, i));
        }
    }
}