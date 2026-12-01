package rosetta.dominio;

import java.util.Collection;
import java.util.Comparator;
import java.util.List;

public final class OfertaSemestre {

    private final List<DisciplinaOfertada> itens;

    public OfertaSemestre(Collection<DisciplinaOfertada> itens) {
        this.itens = itens.stream().sorted(Comparator.comparing(DisciplinaOfertada::codigo)).toList();
        if (this.itens.stream().map(DisciplinaOfertada::codigo).distinct().count() < this.itens.size()) {
            throw new IllegalArgumentException("A oferta repete uma disciplina.");
        }
    }

    List<DisciplinaOfertada> liberadasPara(Aluno aluno) {
        return itens.stream().filter(i -> i.estaLiberadaPara(aluno)).toList();
    }

    List<Bloqueio> bloqueiosPara(Aluno aluno) {
        return itens.stream()
                .filter(i -> i.estaPendentePara(aluno) && !i.estaLiberadaPara(aluno))
                .map(i -> i.bloqueioPara(aluno))
                .toList();
    }
}
