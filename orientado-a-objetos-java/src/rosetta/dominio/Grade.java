package rosetta.dominio;

import java.util.ArrayList;
import java.util.List;
import rosetta.json.JsonLista;
import rosetta.json.ValorJson;

/** Conjunto imutável de disciplinas ofertadas; adicionar produz uma nova grade. */
public final class Grade implements Comparable<Grade> {

    private final List<DisciplinaOfertada> itens;
    private final int cargaTotal;

    public Grade() {
        this(List.of(), 0);
    }

    private Grade(List<DisciplinaOfertada> itens, int cargaTotal) {
        this.itens = itens;
        this.cargaTotal = cargaTotal;
    }

    Grade com(DisciplinaOfertada nova) {
        List<DisciplinaOfertada> ampliada = new ArrayList<>(itens);
        ampliada.add(nova);
        return new Grade(List.copyOf(ampliada), nova.somarCargaA(cargaTotal));
    }

    boolean temConflitoCom(DisciplinaOfertada candidata) {
        return itens.stream().anyMatch(i -> i.conflitaCom(candidata));
    }

    boolean cabeNoTeto(DisciplinaOfertada candidata, int teto) {
        return candidata.somarCargaA(cargaTotal) <= teto;
    }

    boolean temMaisDisciplinasQue(Grade outra) {
        return itens.size() > outra.itens.size();
    }

    boolean podeAlcancar(Grade melhor, int restantes) {
        return itens.size() + restantes >= melhor.itens.size();
    }

    /** Ordem lexicográfica entre as listas de códigos. */
    @Override
    public int compareTo(Grade outra) {
        int comuns = Math.min(itens.size(), outra.itens.size());
        for (int i = 0; i < comuns; i++) {
            int comparacao = itens.get(i).codigo().compareTo(outra.itens.get(i).codigo());
            if (comparacao != 0) {
                return comparacao;
            }
        }
        return Integer.compare(itens.size(), outra.itens.size());
    }

    ValorJson paraJson() {
        return JsonLista.deTextos(itens.stream().map(DisciplinaOfertada::codigo).toList());
    }
}
