package rosetta.dominio;

import java.util.List;
import java.util.Optional;

/** Garante a ordem do enunciado: validar a matriz e só então responder sobre o aluno. */
public final class Planejador {

    private final MatrizCurricular matriz;
    private final OfertaSemestre oferta;
    private final BuscaDeGrades busca;

    public Planejador(MatrizCurricular matriz, OfertaSemestre oferta, BuscaDeGrades busca) {
        this.matriz = matriz;
        this.oferta = oferta;
        this.busca = busca;
    }

    public Relatorio planejarPara(Aluno aluno) {
        return ciclo()
                .<Relatorio>map(RelatorioDeCiclo::new)
                .orElseGet(() -> responder(aluno));
    }

    private Relatorio responder(Aluno aluno) {
        List<DisciplinaOfertada> liberadas = liberadas(aluno);
        return new RelatorioDeMatricula(liberadas, bloqueadas(aluno), gradesMaximas(liberadas));
    }

    // As quatro perguntas, uma a uma (pergunta 1 a 4 do enunciado), para poderem ser medidas separadamente.

    /** Pergunta 1: o caminho que fecha um ciclo de pré-requisitos, se a matriz tiver um. */
    public Optional<List<String>> ciclo() {
        return matriz.encontrarCiclo();
    }

    /** Pergunta 2: disciplinas da oferta que o aluno está liberado a cursar. */
    public List<DisciplinaOfertada> liberadas(Aluno aluno) {
        return oferta.liberadasPara(aluno);
    }

    /** Pergunta 3: disciplinas da oferta bloqueadas, com os pré-requisitos diretos que faltam. */
    public List<Bloqueio> bloqueadas(Aluno aluno) {
        return oferta.bloqueiosPara(aluno);
    }

    /** Pergunta 4: as maiores grades sem conflito e dentro do teto, dadas as disciplinas liberadas. */
    public List<Grade> gradesMaximas(List<DisciplinaOfertada> liberadas) {
        return busca.maiores(liberadas);
    }
}
