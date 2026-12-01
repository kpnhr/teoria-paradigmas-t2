package rosetta.dominio;

import java.util.List;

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
        return matriz.encontrarCiclo()
                .<Relatorio>map(RelatorioDeCiclo::new)
                .orElseGet(() -> responder(aluno));
    }

    private Relatorio responder(Aluno aluno) {
        List<DisciplinaOfertada> liberadas = oferta.liberadasPara(aluno);
        return new RelatorioDeMatricula(liberadas, oferta.bloqueiosPara(aluno), busca.maiores(liberadas));
    }
}
