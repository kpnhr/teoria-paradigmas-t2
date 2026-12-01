package rosetta.dominio;

public final class ConflitoDeHorario implements RestricaoGrade {

    @Override
    public boolean permite(Grade atual, DisciplinaOfertada candidata) {
        return !atual.temConflitoCom(candidata);
    }
}
