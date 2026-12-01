package rosetta;

import java.io.IOException;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;

public final class Main {

    private Main() {
    }

    /** Uso: java -cp out rosetta.Main [matriz.json [oferta.json [historico.json]]] */
    public static void main(String[] args) {
        Path dados = Path.of(Files.isDirectory(Path.of("dados")) ? "dados" : "../dados");
        Path matriz = args.length > 0 ? Path.of(args[0]) : dados.resolve("matriz.json");
        Path oferta = args.length > 1 ? Path.of(args[1]) : dados.resolve("oferta.json");
        Path historico = args.length > 2 ? Path.of(args[2]) : dados.resolve("historico.json");

        try {
            String saida = new CarregadorDeDados(matriz, oferta, historico)
                    .gerarRelatorio().paraJson().serializar();
            new PrintStream(System.out, true, StandardCharsets.UTF_8).println(saida);
        } catch (IOException e) {
            falhar("Não foi possível ler o arquivo: " + e.getMessage());
        } catch (IllegalArgumentException | ArithmeticException e) {
            falhar("Dados inválidos: " + e.getMessage());
        }
    }

    private static void falhar(String mensagem) {
        System.err.println(mensagem);
        System.exit(1);
    }
}
