package rosetta;

import rosetta.dominio.Aluno;
import rosetta.dominio.Planejador;

/** Um planejador já montado com os dados de entrada, junto do aluno a ser consultado. */
public record Cenario(Planejador planejador, Aluno aluno) {
}
