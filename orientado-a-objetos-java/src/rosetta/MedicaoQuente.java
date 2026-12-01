package rosetta;

import java.io.IOException;
import java.nio.file.Path;
import java.util.function.Supplier;
import rosetta.dominio.Relatorio;
import rosetta.json.ValorJson;

/**
 * Regime quente: repete as quatro perguntas no mesmo processo e imprime o tempo de cada
 * iteração, em milissegundos, um por linha. O descarte do aquecimento fica com quem chama.
 */
public final class MedicaoQuente {

    /** Escrita volátil: impede que o JIT elimine o cálculo por o resultado não ser usado. */
    private static volatile ValorJson ultimaResposta;

    private MedicaoQuente() {
    }

    /** Uso: java -cp out rosetta.MedicaoQuente matriz.json oferta.json historico.json iteracoes */
    public static void main(String[] args) throws IOException {
        if (args.length != 4) {
            System.err.println("Uso: MedicaoQuente matriz.json oferta.json historico.json iteracoes");
            System.exit(1);
        }
        Supplier<Relatorio> perguntas = new CarregadorDeDados(
                Path.of(args[0]), Path.of(args[1]), Path.of(args[2])).carregar();

        long[] duracoes = new long[Integer.parseInt(args[3])];
        for (int i = 0; i < duracoes.length; i++) {
            long inicio = System.nanoTime();
            // paraJson monta a resposta em memória, sem gerar o texto nem imprimir.
            ultimaResposta = perguntas.get().paraJson();
            duracoes[i] = System.nanoTime() - inicio;
        }
        for (long duracao : duracoes) {
            System.out.println(duracao / 1_000_000.0);
        }
    }
}
