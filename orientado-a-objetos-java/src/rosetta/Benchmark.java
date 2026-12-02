package rosetta;

import java.io.IOException;
import java.io.Writer;
import java.util.function.Supplier;

/**
 * Modo de medição (variável de ambiente T2_BENCH): executa cada uma das quatro perguntas N vezes
 * e escreve, em vez da resposta do problema, o tempo médio e o tempo de cada execução, em segundos.
 *
 * <p>Mesma convenção das versões em Go e Python do grupo: 100 execuções de aquecimento descartadas
 * antes das medidas, e a pergunta 4 cronometrada junto com o cálculo das liberadas que a alimenta.
 * Os resultados são guardados num campo volátil para o JIT não eliminar o cálculo. Cada amostra
 * inclui o custo de duas chamadas a {@code System.nanoTime()}. Se a matriz tiver ciclo, só a pergunta 1 é executada,
 * como no modo normal; as demais saem com média {@code null} e lista vazia.
 */
public final class Benchmark {

    private static final int AQUECIMENTO = 100;

    private static volatile Object ultimoResultado;

    private final Cenario cenario;
    private final int repeticoes;

    public Benchmark(Cenario cenario, int repeticoes) {
        if (repeticoes <= 0) {
            throw new IllegalArgumentException("O número de repetições deve ser positivo: " + repeticoes);
        }
        this.cenario = cenario;
        this.repeticoes = repeticoes;
    }

    public void executar(Writer saida) throws IOException {
        var planejador = cenario.planejador();
        var aluno = cenario.aluno();

        long[] ciclo = medir(planejador::ciclo);
        boolean temCiclo = planejador.ciclo().isPresent();

        long[] liberadas = null;
        long[] bloqueadas = null;
        long[] grades = null;
        if (!temCiclo) {
            liberadas = medir(() -> planejador.liberadas(aluno));
            bloqueadas = medir(() -> planejador.bloqueadas(aluno));
            grades = medir(() -> planejador.gradesMaximas(planejador.liberadas(aluno)));
        }

        saida.write("{\n  \"run_count\": " + repeticoes + ",\n");
        escreverMedias(saida, ciclo, liberadas, bloqueadas, grades);
        escreverRuns(saida, "runs_ciclo", ciclo, true);
        escreverRuns(saida, "runs_liberadas", liberadas, true);
        escreverRuns(saida, "runs_bloqueadas", bloqueadas, true);
        escreverRuns(saida, "runs_grades_maximas", grades, false);
        saida.write("}\n");
        saida.flush();
    }

    private long[] medir(Supplier<Object> funcao) {
        for (int i = 0; i < AQUECIMENTO; i++) {
            ultimoResultado = funcao.get();
        }
        long[] nanos = new long[repeticoes];
        for (int i = 0; i < repeticoes; i++) {
            long inicio = System.nanoTime();
            ultimoResultado = funcao.get();
            nanos[i] = System.nanoTime() - inicio;
        }
        return nanos;
    }

    private void escreverMedias(Writer saida, long[]... amostras) throws IOException {
        String[] chaves = {"media_ciclo", "media_liberadas", "media_bloqueadas", "media_grades_maximas"};
        for (int i = 0; i < chaves.length; i++) {
            saida.write("  \"" + chaves[i] + "\": " + media(amostras[i]) + ",\n");
        }
    }

    private String media(long[] nanos) {
        if (nanos == null) {
            return "null";
        }
        long soma = 0;
        for (long n : nanos) {
            soma += n;
        }
        return Double.toString(soma / (double) nanos.length / 1e9);
    }

    private void escreverRuns(Writer saida, String chave, long[] nanos, boolean virgula) throws IOException {
        saida.write("  \"" + chave + "\": [");
        if (nanos != null) {
            for (int i = 0; i < nanos.length; i++) {
                if (i > 0) {
                    saida.write(", ");
                }
                saida.write(Double.toString(nanos[i] / 1e9));
            }
        }
        saida.write(virgula ? "],\n" : "]\n");
    }
}
