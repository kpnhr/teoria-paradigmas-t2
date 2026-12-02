package rosetta;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import java.util.function.Supplier;
import rosetta.dominio.Aluno;
import rosetta.dominio.BuscaDeGrades;
import rosetta.dominio.ConflitoDeHorario;
import rosetta.dominio.Disciplina;
import rosetta.dominio.DisciplinaOfertada;
import rosetta.dominio.Horario;
import rosetta.dominio.MatrizCurricular;
import rosetta.dominio.OfertaSemestre;
import rosetta.dominio.Planejador;
import rosetta.dominio.Relatorio;
import rosetta.dominio.TetoDeCargaHoraria;
import rosetta.json.LeitorJson;
import rosetta.json.ValorJson;

/** Fronteira de entrada: lê os três arquivos e monta os objetos do domínio. */
public final class CarregadorDeDados {

    private final Path matriz;
    private final Path oferta;
    private final Path historico;

    public CarregadorDeDados(Path matriz, Path oferta, Path historico) {
        this.matriz = matriz;
        this.oferta = oferta;
        this.historico = historico;
    }

    public Relatorio gerarRelatorio() throws IOException {
        return carregar().get();
    }

    /** Lê os arquivos uma vez; cada chamada ao resultado responde de novo às quatro perguntas. */
    public Supplier<Relatorio> carregar() throws IOException {
        Cenario cenario = montar();
        return () -> cenario.planejador().planejarPara(cenario.aluno());
    }

    /** Lê os arquivos uma vez e devolve o planejador com o aluno, prontos para responder. */
    public Cenario montar() throws IOException {
        MatrizCurricular curricular = montarMatriz(ler(matriz));
        OfertaSemestre semestre = montarOferta(ler(oferta), curricular);
        ValorJson dadosDoAluno = ler(historico);

        BuscaDeGrades busca = new BuscaDeGrades(List.of(
                new TetoDeCargaHoraria(dadosDoAluno.campo("teto_ch").inteiro()),
                new ConflitoDeHorario()));
        Aluno aluno = new Aluno(dadosDoAluno.campo("aprovadas").textos());

        return new Cenario(new Planejador(curricular, semestre, busca), aluno);
    }

    private ValorJson ler(Path arquivo) throws IOException {
        return new LeitorJson(Files.readString(arquivo)).ler();
    }

    private MatrizCurricular montarMatriz(ValorJson json) {
        return new MatrizCurricular(json.campo("disciplinas").itens().stream()
                .map(d -> new Disciplina(
                        d.campo("codigo").texto(),
                        d.campo("ch").inteiro(),
                        d.campo("prerequisitos").textos()))
                .toList());
    }

    private OfertaSemestre montarOferta(ValorJson json, MatrizCurricular curricular) {
        return new OfertaSemestre(json.campo("oferta").itens().stream()
                .map(item -> new DisciplinaOfertada(
                        curricular.disciplina(item.campo("codigo").texto()),
                        item.campo("horarios").itens().stream()
                                .map(h -> new Horario(h.campo("dia").texto(), h.campo("turno").texto()))
                                .toList()))
                .toList());
    }
}
