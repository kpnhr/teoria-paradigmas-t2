package rosetta.dominio;

public final class TetoDeCargaHoraria implements RestricaoGrade {

    private final int teto;

    public TetoDeCargaHoraria(int teto) {
        if (teto < 0) {
            throw new IllegalArgumentException("O teto de carga horária não pode ser negativo.");
        }
        this.teto = teto;
    }

    @Override
    public boolean permite(Grade atual, DisciplinaOfertada candidata) {
        return atual.cabeNoTeto(candidata, teto);
    }
}
