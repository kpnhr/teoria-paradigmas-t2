package rosetta.dominio;

import java.util.Collection;
import java.util.List;

public final class Disciplina {

    private final String codigo;
    private final int cargaHoraria;
    private final List<String> preRequisitos;

    public Disciplina(String codigo, int cargaHoraria, Collection<String> preRequisitos) {
        if (cargaHoraria <= 0) {
            throw new IllegalArgumentException("Carga horária deve ser positiva: " + codigo);
        }
        this.codigo = codigo;
        this.cargaHoraria = cargaHoraria;
        this.preRequisitos = preRequisitos.stream().distinct().sorted().toList();
    }

    public boolean jaFoiCursadaPor(Aluno aluno) {
        return aluno.foiAprovadoEm(codigo);
    }

    /** Pré-requisitos diretos (não transitivos) que o aluno ainda não cumpriu, em ordem de código. */
    public List<String> pendenciasDe(Aluno aluno) {
        return preRequisitos.stream().filter(p -> !aluno.foiAprovadoEm(p)).toList();
    }

    public boolean estaLiberadaPara(Aluno aluno) {
        return !jaFoiCursadaPor(aluno) && pendenciasDe(aluno).isEmpty();
    }

    public Bloqueio bloqueioPara(Aluno aluno) {
        return new Bloqueio(codigo, pendenciasDe(aluno));
    }

    int somarCargaA(int horas) {
        return Math.addExact(horas, cargaHoraria);
    }

    String codigo() {
        return codigo;
    }

    List<String> preRequisitos() {
        return preRequisitos;
    }
}
