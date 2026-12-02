package rosetta;

import java.io.BufferedWriter;
import java.io.IOException;
import java.io.OutputStreamWriter;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;

public final class Main {

    private Main() {
    }

    /**
     * Uso: java -cp out rosetta.Main [matriz.json [oferta.json [historico.json]]]
     *
     * <p>Com a variável de ambiente T2_BENCH definida (número de repetições), imprime os tempos
     * de cada pergunta em vez da resposta do problema; veja {@link Benchmark}.
     */
    public static void main(String[] args) {
        Path dados = Path.of(Files.isDirectory(Path.of("dados")) ? "dados" : "../dados");
        Path matriz = args.length > 0 ? Path.of(args[0]) : dados.resolve("matriz.json");
        Path oferta = args.length > 1 ? Path.of(args[1]) : dados.resolve("oferta.json");
        Path historico = args.length > 2 ? Path.of(args[2]) : dados.resolve("historico.json");

        try {
            CarregadorDeDados carregador = new CarregadorDeDados(matriz, oferta, historico);
            String bench = System.getenv("T2_BENCH");
            if (bench == null) {
                String saida = carregador.gerarRelatorio().paraJson().serializar();
                new PrintStream(System.out, true, StandardCharsets.UTF_8).println(saida);
            } else {
                var saida = new BufferedWriter(new OutputStreamWriter(System.out, StandardCharsets.UTF_8), 1 << 16);
                new Benchmark(carregador.montar(), repeticoes(bench)).executar(saida);
            }
        } catch (IOException e) {
            falhar("Não foi possível ler o arquivo: " + e.getMessage());
        } catch (IllegalArgumentException | ArithmeticException e) {
            falhar("Dados inválidos: " + e.getMessage());
        }
    }

    private static int repeticoes(String valor) {
        try {
            return Integer.parseInt(valor.trim());
        } catch (NumberFormatException e) {
            throw new IllegalArgumentException("T2_BENCH deve ser um inteiro positivo, mas é \"" + valor + "\"");
        }
    }

    private static void falhar(String mensagem) {
        System.err.println(mensagem);
        System.exit(1);
    }
}
