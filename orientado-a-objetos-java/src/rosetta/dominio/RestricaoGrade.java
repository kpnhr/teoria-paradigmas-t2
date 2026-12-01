package rosetta.dominio;

public interface RestricaoGrade {

    boolean permite(Grade atual, DisciplinaOfertada candidata);
}
