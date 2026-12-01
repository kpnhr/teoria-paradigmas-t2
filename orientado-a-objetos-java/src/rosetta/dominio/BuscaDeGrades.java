package rosetta.dominio;

import java.util.ArrayList;
import java.util.List;

/**
 * Busca com retrocesso pelas grades com o maior número de disciplinas.
 * Pressupõe restrições monotônicas: se um conjunto é recusado, nenhum que o contenha é aceito.
 */
public final class BuscaDeGrades {

    private final List<RestricaoGrade> restricoes;

    public BuscaDeGrades(List<RestricaoGrade> restricoes) {
        this.restricoes = List.copyOf(restricoes);
    }

    List<Grade> maiores(List<DisciplinaOfertada> candidatas) {
        // A grade vazia é sempre válida, então a resposta nunca é uma lista vazia.
        List<Grade> melhores = new ArrayList<>(List.of(new Grade()));
        explorar(candidatas, 0, new Grade(), melhores);
        return melhores.stream().sorted().toList();
    }

    private void explorar(List<DisciplinaOfertada> candidatas, int indice, Grade atual, List<Grade> melhores) {
        // Poda: nem com todas as restantes este ramo empata com o melhor tamanho.
        if (!atual.podeAlcancar(melhores.get(0), candidatas.size() - indice)) {
            return;
        }
        if (indice == candidatas.size()) {
            registrar(atual, melhores);
            return;
        }
        DisciplinaOfertada candidata = candidatas.get(indice);
        if (restricoes.stream().allMatch(r -> r.permite(atual, candidata))) {
            explorar(candidatas, indice + 1, atual.com(candidata), melhores);
        }
        explorar(candidatas, indice + 1, atual, melhores);
    }

    private void registrar(Grade grade, List<Grade> melhores) {
        Grade referencia = melhores.get(0);
        if (grade.temMaisDisciplinasQue(referencia)) {
            melhores.clear();
            melhores.add(grade);
        } else if (!referencia.temMaisDisciplinasQue(grade) && grade.compareTo(referencia) != 0) {
            // Empate. A comparação evita registrar a grade vazia inicial duas vezes.
            melhores.add(grade);
        }
    }
}
