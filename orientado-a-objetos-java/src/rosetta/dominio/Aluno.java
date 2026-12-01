package rosetta.dominio;

import java.util.Collection;
import java.util.HashSet;
import java.util.Set;

public final class Aluno {

    private final Set<String> aprovadas;

    public Aluno(Collection<String> codigosAprovados) {
        this.aprovadas = Set.copyOf(new HashSet<>(codigosAprovados));
    }

    public boolean foiAprovadoEm(String codigo) {
        return aprovadas.contains(codigo);
    }
}
