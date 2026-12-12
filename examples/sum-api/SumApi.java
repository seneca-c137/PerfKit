import com.sun.net.httpserver.HttpServer;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;

public class SumApi {
    static int sumList() {
        var numbers = new ArrayList<Integer>(10_000);
        for (int i = 0; i < 10_000; i++) numbers.add(i);
        int total = 0;
        for (int number : numbers) total += number;
        return total;
    }

    static int sumLoop() {
        int total = 0;
        for (int i = 0; i < 10_000; i++) total += i;
        return total;
    }

    public static void main(String[] args) throws Exception {
        int port = args.length == 0 ? 8080 : Integer.parseInt(args[0]);
        var server = HttpServer.create(new InetSocketAddress("127.0.0.1", port), 0);
        server.createContext("/", exchange -> {
            try (exchange) {
                String response = switch (exchange.getRequestURI().getPath()) {
                    case "/sum/list" -> Integer.toString(sumList());
                    case "/sum/loop" -> Integer.toString(sumLoop());
                    default -> null;
                };
                if (response == null) {
                    exchange.sendResponseHeaders(404, -1);
                    return;
                }
                byte[] body = response.getBytes(StandardCharsets.UTF_8);
                exchange.getResponseHeaders().set("Content-Type", "text/plain; charset=utf-8");
                exchange.sendResponseHeaders(200, body.length);
                exchange.getResponseBody().write(body);
            }
        });
        server.start();
        System.out.printf("PID %d   http://127.0.0.1:%d/sum/{list,loop}%n",
                ProcessHandle.current().pid(), server.getAddress().getPort());
    }
}
