package rosetta.json;

import java.math.BigDecimal;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/** Analisador JSON mínimo (descida recursiva), para o projeto não ter dependências externas. */
public final class LeitorJson {

    private static final Pattern NUMERO = Pattern.compile("-?(0|[1-9]\\d*)(\\.\\d+)?([eE][+-]?\\d+)?");

    private final String fonte;
    private int posicao;

    public LeitorJson(String fonte) {
        // Alguns editores do Windows gravam a marca BOM no início do arquivo.
        this.fonte = fonte.startsWith("﻿") ? fonte.substring(1) : fonte;
    }

    public ValorJson ler() {
        posicao = 0;
        ValorJson valor = lerValor();
        pularEspacos();
        if (posicao < fonte.length()) {
            throw erro("conteúdo após o fim do documento");
        }
        return valor;
    }

    private ValorJson lerValor() {
        pularEspacos();
        if (consumir("{")) return lerObjeto();
        if (consumir("[")) return lerLista();
        if (consumir("\"")) return new JsonTexto(lerTexto());
        if (consumir("null")) return JsonLiteral.NULO;
        if (consumir("true")) return JsonLiteral.VERDADEIRO;
        if (consumir("false")) return JsonLiteral.FALSO;
        return lerNumero();
    }

    private ValorJson lerObjeto() {
        Map<String, ValorJson> campos = new LinkedHashMap<>();
        pularEspacos();
        if (consumir("}")) return new JsonObjeto(campos);
        do {
            pularEspacos();
            exigir("\"");
            String nome = lerTexto();
            pularEspacos();
            exigir(":");
            if (campos.put(nome, lerValor()) != null) {
                throw erro("chave repetida: " + nome);
            }
            pularEspacos();
        } while (consumir(","));
        exigir("}");
        return new JsonObjeto(campos);
    }

    private ValorJson lerLista() {
        List<ValorJson> itens = new ArrayList<>();
        pularEspacos();
        if (consumir("]")) return new JsonLista(itens);
        do {
            itens.add(lerValor());
            pularEspacos();
        } while (consumir(","));
        exigir("]");
        return new JsonLista(itens);
    }

    /** Lê o restante de um texto cuja aspa de abertura já foi consumida. */
    private String lerTexto() {
        StringBuilder texto = new StringBuilder();
        while (true) {
            char c = proximo();
            if (c == '"') return texto.toString();
            if (c < 0x20) throw erro("caractere de controle dentro de texto");
            texto.append(c == '\\' ? lerEscape() : c);
        }
    }

    private char lerEscape() {
        char c = proximo();
        return switch (c) {
            case '"', '\\', '/' -> c;
            case 'b' -> '\b';
            case 'f' -> '\f';
            case 'n' -> '\n';
            case 'r' -> '\r';
            case 't' -> '\t';
            case 'u' -> lerUnicode();
            default -> throw erro("escape desconhecido: \\" + c);
        };
    }

    private char lerUnicode() {
        int codigo = 0;
        for (int i = 0; i < 4; i++) {
            int digito = Character.digit(proximo(), 16);
            if (digito < 0) throw erro("escape \\u inválido");
            codigo = codigo * 16 + digito;
        }
        return (char) codigo;
    }

    private ValorJson lerNumero() {
        Matcher m = NUMERO.matcher(fonte).region(posicao, fonte.length());
        if (!m.lookingAt()) throw erro("valor esperado");
        posicao = m.end();
        return new JsonNumero(new BigDecimal(m.group()));
    }

    private char proximo() {
        if (posicao >= fonte.length()) throw erro("fim inesperado");
        return fonte.charAt(posicao++);
    }

    private void pularEspacos() {
        while (posicao < fonte.length() && " \t\r\n".indexOf(fonte.charAt(posicao)) >= 0) posicao++;
    }

    private boolean consumir(String esperado) {
        if (!fonte.startsWith(esperado, posicao)) return false;
        posicao += esperado.length();
        return true;
    }

    private void exigir(String esperado) {
        if (!consumir(esperado)) throw erro("esperado '" + esperado + "'");
    }

    private IllegalArgumentException erro(String motivo) {
        return new IllegalArgumentException("JSON inválido na posição " + posicao + ": " + motivo);
    }
}
