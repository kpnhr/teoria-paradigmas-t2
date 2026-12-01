package rosetta.dominio;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import rosetta.json.JsonLista;
import rosetta.json.JsonLiteral;
import rosetta.json.JsonObjeto;
import rosetta.json.ValorJson;

/** Matriz válida: respostas às perguntas sobre o aluno. */
public final class RelatorioDeMatricula implements Relatorio {

    private final List<DisciplinaOfertada> liberadas;
    private final List<Bloqueio> bloqueios;
    private final List<Grade> grades;

    RelatorioDeMatricula(List<DisciplinaOfertada> liberadas, List<Bloqueio> bloqueios, List<Grade> grades) {
        this.liberadas = List.copyOf(liberadas);
        this.bloqueios = List.copyOf(bloqueios);
        this.grades = List.copyOf(grades);
    }

    @Override
    public ValorJson paraJson() {
        Map<String, ValorJson> campos = new LinkedHashMap<>();
        campos.put("ciclo", JsonLiteral.NULO);
        campos.put("liberadas", JsonLista.deTextos(liberadas.stream().map(DisciplinaOfertada::codigo).toList()));
        campos.put("bloqueadas", new JsonLista(bloqueios.stream().map(Bloqueio::paraJson).toList()));
        campos.put("grades_maximas", new JsonLista(grades.stream().map(Grade::paraJson).toList()));
        return new JsonObjeto(campos);
    }
}
