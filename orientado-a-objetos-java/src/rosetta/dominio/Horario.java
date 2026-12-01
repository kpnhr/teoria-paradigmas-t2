package rosetta.dominio;

import java.util.Objects;

/** Um encontro semanal. Dois horários iguais (mesmo dia e turno) representam o mesmo encontro. */
public final class Horario {

    private final String dia;
    private final String turno;

    public Horario(String dia, String turno) {
        this.dia = Objects.requireNonNull(dia);
        this.turno = Objects.requireNonNull(turno);
    }

    @Override
    public boolean equals(Object outro) {
        // Exigência do contrato de Object.equals; não substitui despacho dinâmico.
        return outro != null && outro.getClass() == Horario.class
                && dia.equals(((Horario) outro).dia)
                && turno.equals(((Horario) outro).turno);
    }

    @Override
    public int hashCode() {
        return Objects.hash(dia, turno);
    }
}
