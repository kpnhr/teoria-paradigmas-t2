package rosetta.dominio;

import java.util.ArrayList;
import java.util.Collection;
import java.util.HashSet;
import java.util.List;
import java.util.Optional;
import java.util.Set;
import java.util.SortedMap;
import java.util.TreeMap;

public final class MatrizCurricular {

    // TreeMap: o percurso, e portanto o ciclo relatado, não depende da ordem do arquivo.
    private final SortedMap<String, Disciplina> disciplinas = new TreeMap<>();

    public MatrizCurricular(Collection<Disciplina> lista) {
        for (Disciplina d : lista) {
            if (disciplinas.put(d.codigo(), d) != null) {
                throw new IllegalArgumentException("Disciplina repetida na matriz: " + d.codigo());
            }
        }
        for (Disciplina d : disciplinas.values()) {
            for (String preRequisito : d.preRequisitos()) {
                if (!disciplinas.containsKey(preRequisito)) {
                    throw new IllegalArgumentException(
                            d.codigo() + " exige uma disciplina inexistente: " + preRequisito);
                }
            }
        }
    }

    public Disciplina disciplina(String codigo) {
        Disciplina d = disciplinas.get(codigo);
        if (d == null) {
            throw new IllegalArgumentException("Disciplina não consta na matriz: " + codigo);
        }
        return d;
    }

    /** O caminho que fecha um ciclo de pré-requisitos (primeiro código repetido no fim), se houver. */
    public Optional<List<String>> encontrarCiclo() {
        Set<String> concluidas = new HashSet<>();
        List<String> caminho = new ArrayList<>();
        for (String codigo : disciplinas.keySet()) {
            Optional<List<String>> ciclo = percorrer(codigo, caminho, concluidas);
            if (ciclo.isPresent()) {
                return ciclo;
            }
        }
        return Optional.empty();
    }

    private Optional<List<String>> percorrer(String atual, List<String> caminho, Set<String> concluidas) {
        if (concluidas.contains(atual)) {
            return Optional.empty();
        }
        int inicio = caminho.indexOf(atual);
        if (inicio >= 0) {
            List<String> ciclo = new ArrayList<>(caminho.subList(inicio, caminho.size()));
            ciclo.add(atual);
            return Optional.of(List.copyOf(ciclo));
        }
        caminho.add(atual);
        for (String preRequisito : disciplinas.get(atual).preRequisitos()) {
            Optional<List<String>> ciclo = percorrer(preRequisito, caminho, concluidas);
            if (ciclo.isPresent()) {
                return ciclo;
            }
        }
        caminho.remove(caminho.size() - 1);
        concluidas.add(atual);
        return Optional.empty();
    }
}
