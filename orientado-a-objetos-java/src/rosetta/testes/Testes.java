package rosetta.testes;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import rosetta.CarregadorDeDados;
import rosetta.json.LeitorJson;

/** Roda os cinco casos do enunciado e compara com as saídas esperadas. */
public final class Testes {

    private int falhas;

    public static void main(String[] args) throws IOException {
        Testes testes = new Testes();
        testes.caso("caso1", "matriz.json", "historico.json");
        testes.caso("caso2", "caso2_ciclo.json", "historico.json");
        testes.caso("caso3", "matriz.json", "caso3_historico_vazio.json");
        testes.caso("caso4", "matriz.json", "caso4_historico_completo.json");
        testes.caso("caso5", "matriz.json", "caso5_teto_reduzido.json");
        System.out.println(testes.falhas == 0 ? "5/5 casos corretos" : testes.falhas + " caso(s) com falha");
        System.exit(testes.falhas == 0 ? 0 : 1);
    }

    private void caso(String nome, String matriz, String historico) throws IOException {
        Path dados = Path.of("dados");
        String obtido = new CarregadorDeDados(
                dados.resolve(matriz), dados.resolve("oferta.json"), dados.resolve(historico))
                .gerarRelatorio().paraJson().serializar();
        // Reserializar o esperado elimina diferenças de espaços e quebras de linha.
        String esperado = new LeitorJson(Files.readString(Path.of("esperado", nome + ".json")))
                .ler().serializar();
        boolean ok = obtido.equals(esperado);
        System.out.println(nome + ": " + (ok ? "OK" : "FALHOU\n  esperado: " + esperado + "\n  obtido:   " + obtido));
        if (!ok) {
            falhas++;
        }
    }
}
