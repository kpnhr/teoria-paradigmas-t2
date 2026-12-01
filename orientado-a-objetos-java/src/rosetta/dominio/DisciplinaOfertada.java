package rosetta.dominio;

import java.util.Collection;
import java.util.Collections;
import java.util.HashSet;
import java.util.Set;

/** Uma disciplina da matriz com os horários em que será ofertada. */
public final class DisciplinaOfertada {

    private final Disciplina disciplina;
    private final Set<Horario> horarios;

    public DisciplinaOfertada(Disciplina disciplina, Collection<Horario> horarios) {
        this.disciplina = disciplina;
        this.horarios = Set.copyOf(new HashSet<>(horarios));
    }

    boolean conflitaCom(DisciplinaOfertada outra) {
        return !Collections.disjoint(horarios, outra.horarios);
    }

    boolean estaPendentePara(Aluno aluno) {
        return !disciplina.jaFoiCursadaPor(aluno);
    }

    boolean estaLiberadaPara(Aluno aluno) {
        return disciplina.estaLiberadaPara(aluno);
    }

    Bloqueio bloqueioPara(Aluno aluno) {
        return disciplina.bloqueioPara(aluno);
    }

    int somarCargaA(int horas) {
        return disciplina.somarCargaA(horas);
    }

    String codigo() {
        return disciplina.codigo();
    }
}
