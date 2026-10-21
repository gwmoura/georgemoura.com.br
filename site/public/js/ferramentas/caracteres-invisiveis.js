// Detector de caracteres invisíveis: encontra, marca e remove caracteres Unicode que não aparecem na tela
(function () {
  var text = document.getElementById('texto');
  if (!text) return;
  var el = {};
  ['mostrar-comuns', 'trocar-tipograficos', 'total', 'status', 'detalhes', 'marcado', 'resumo', 'posicoes', 'posicoes-nota', 'resultado', 'limpar'].forEach(function (id) {
    el[id] = document.getElementById(id);
  });
  var number = new Intl.NumberFormat('pt-BR');
  var MAX_ROWS = 200;
  var pictographic = /\p{Extended_Pictographic}/u;

  var WHY = {
    zero: 'Não ocupa espaço nem aparece, mas existe no texto. Faz comparações e buscas falharem (WHERE, ==, LIKE).',
    espaco: 'Parece um espaço, mas não é o espaço normal. TRIM, split e regex por espaço costumam ignorá-lo.',
    direcao: 'Muda a direção de leitura do texto. Pode embaralhar a ordem na tela e confundir comparações.',
    controle: 'Caractere de controle. Pode truncar strings, quebrar SQL, CSV e JSON.',
    quebra: 'Parece uma quebra de linha, mas nem todo parser a trata como tal. Quebra strings em JavaScript e JSON.',
    tipografico: 'Visível, mas diferente do ASCII. Aspas e hífens tipográficos quebram SQL, código e comparações.',
    comum: 'Tab ou quebra de linha. É normal em textos, mostrado só porque você pediu.'
  };

  // Caracteres com nome e categoria; ação: remove | space | newline | keep | texto de substituição
  var TABLE = {
    0x00A0: ['NBSP (espaço não separável)', 'espaco', 'space'],
    0x00AD: ['Soft hyphen (hífen invisível)', 'zero', 'remove'],
    0x034F: ['Combining grapheme joiner', 'zero', 'remove'],
    0x061C: ['Arabic letter mark', 'direcao', 'remove'],
    0x1680: ['Ogham space mark', 'espaco', 'space'],
    0x180E: ['Mongolian vowel separator', 'zero', 'remove'],
    0x200B: ['Zero-width space', 'zero', 'remove'],
    0x200C: ['Zero-width non-joiner', 'zero', 'remove'],
    0x200D: ['Zero-width joiner', 'zero', 'remove'],
    0x200E: ['Left-to-right mark', 'direcao', 'remove'],
    0x200F: ['Right-to-left mark', 'direcao', 'remove'],
    0x2028: ['Line separator', 'quebra', 'newline'],
    0x2029: ['Paragraph separator', 'quebra', 'newline'],
    0x202A: ['Left-to-right embedding', 'direcao', 'remove'],
    0x202B: ['Right-to-left embedding', 'direcao', 'remove'],
    0x202C: ['Pop directional formatting', 'direcao', 'remove'],
    0x202D: ['Left-to-right override', 'direcao', 'remove'],
    0x202E: ['Right-to-left override', 'direcao', 'remove'],
    0x202F: ['Narrow no-break space', 'espaco', 'space'],
    0x205F: ['Medium mathematical space', 'espaco', 'space'],
    0x2060: ['Word joiner', 'zero', 'remove'],
    0x2061: ['Function application (invisível)', 'zero', 'remove'],
    0x2062: ['Invisible times', 'zero', 'remove'],
    0x2063: ['Invisible separator', 'zero', 'remove'],
    0x2064: ['Invisible plus', 'zero', 'remove'],
    0x3000: ['Ideographic space', 'espaco', 'space'],
    0xFEFF: ['BOM / zero-width no-break space', 'zero', 'remove'],
    0xFFFC: ['Object replacement character', 'zero', 'remove'],
    0x201C: ['Aspas duplas curvas (abre)', 'tipografico', '"'],
    0x201D: ['Aspas duplas curvas (fecha)', 'tipografico', '"'],
    0x201E: ['Aspas duplas baixas', 'tipografico', '"'],
    0x2018: ['Aspas simples curvas (abre)', 'tipografico', "'"],
    0x2019: ['Aspas simples curvas (fecha) / apóstrofo', 'tipografico', "'"],
    0x201A: ['Aspas simples baixas', 'tipografico', "'"],
    0x2013: ['En dash (travessão curto)', 'tipografico', '-'],
    0x2014: ['Em dash (travessão longo)', 'tipografico', '-'],
    0x2212: ['Sinal de menos matemático', 'tipografico', '-'],
    0x2026: ['Reticências (um só caractere)', 'tipografico', '...']
  };
  var CONTROL_NAMES = { 0: 'NUL (nulo)', 7: 'BEL (alerta)', 8: 'Backspace', 11: 'Tabulação vertical', 12: 'Form feed', 27: 'ESC (escape)', 127: 'DEL' };
  var COMMON_NAMES = { 9: 'TAB', 10: 'LF (quebra de linha)', 13: 'CR (retorno de carro)' };

  function hex(cp) {
    var h = cp.toString(16).toUpperCase();
    while (h.length < 4) h = '0' + h;
    return 'U+' + h;
  }

  // Devolve {name, cat, action} ou null para caracteres normais
  function classify(cp) {
    if (TABLE[cp]) return { name: TABLE[cp][0], cat: TABLE[cp][1], action: TABLE[cp][2] };
    if (cp === 9 || cp === 10 || cp === 13) return { name: COMMON_NAMES[cp], cat: 'comum', action: 'keep' };
    if (cp <= 0x1F || (cp >= 0x7F && cp <= 0x9F)) return { name: CONTROL_NAMES[cp] || 'Caractere de controle', cat: 'controle', action: 'remove' };
    if (cp >= 0x2000 && cp <= 0x200A) return { name: 'Espaço de largura especial', cat: 'espaco', action: 'space' };
    if (cp >= 0x2066 && cp <= 0x2069) return { name: 'Isolamento de direção', cat: 'direcao', action: 'remove' };
    if (cp >= 0xFE00 && cp <= 0xFE0F) return { name: 'Variation selector', cat: 'zero', action: 'remove' };
    if (cp >= 0xE0000 && cp <= 0xE007F) return { name: 'Tag character (invisível)', cat: 'zero', action: 'remove' };
    return null;
  }

  // Analisa o texto: lista de ocorrências suspeitas + quantos caracteres são parte legítima de emoji
  function analyze(str) {
    var cps = Array.from(str);
    var hits = [];
    var emojiParts = 0;
    var line = 1, col = 0, inTags = false;
    for (var i = 0; i < cps.length; i++) {
      var ch = cps[i], cp = ch.codePointAt(0);
      col++;
      var info = classify(cp);
      var prev = cps[i - 1] || '', next = cps[i + 1] || '';
      if (info) {
        var legit = false;
        if (cp === 0x200D) legit = (pictographic.test(prev) || prev === '️') && pictographic.test(next);
        else if (cp === 0xFE0F || cp === 0xFE0E) legit = pictographic.test(prev) || /^[0-9#*]$/.test(prev);
        else if (cp >= 0xE0020 && cp <= 0xE007F) legit = inTags || prev === '\u{1F3F4}';
        inTags = cp >= 0xE0020 && cp <= 0xE007F && legit;
        if (legit) {
          emojiParts++;
          info = { legit: true };
        }
      } else {
        inTags = false;
      }
      if (info) hits.push({ i: i, cp: cp, ch: ch, line: line, col: col, info: info });
      if (cp === 10 || cp === 0x2028 || cp === 0x2029) { line++; col = 0; }
    }
    return { cps: cps, hits: hits, emojiParts: emojiParts };
  }

  function clean(cps, hits, typographic) {
    var byIndex = {};
    hits.forEach(function (h) { byIndex[h.i] = h; });
    return cps.map(function (ch, i) {
      var h = byIndex[i];
      if (!h || h.info.legit) return ch;
      var a = h.info.action;
      if (a === 'remove') return '';
      if (a === 'space') return ' ';
      if (a === 'newline') return '\n';
      if (a === 'keep') return ch;
      return typographic ? a : ch;
    }).join('');
  }

  function cell(tr, value) {
    var td = document.createElement('td');
    td.textContent = value;
    tr.appendChild(td);
    return td;
  }

  function render() {
    var str = text.value;
    var showCommon = el['mostrar-comuns'].checked;
    var result = analyze(str);
    var cleanHits = result.hits.filter(function (h) { return !h.info.legit; });
    var shown = cleanHits.filter(function (h) { return showCommon || h.info.cat !== 'comum'; });

    el.total.textContent = number.format(shown.length);
    if (!str) el.status.textContent = 'Cole um texto para analisar.';
    else if (!shown.length) el.status.textContent = 'Nenhum caractere suspeito encontrado.' + (result.emojiParts ? ' (' + result.emojiParts + ' caractere(s) invisível(is) fazem parte de emojis e foram ignorados.)' : '');
    else el.status.textContent = 'Encontrados ' + shown.length + ' no total.' + (result.emojiParts ? ' Mais ' + result.emojiParts + ' fazem parte de emojis e foram ignorados.' : '');
    el.detalhes.hidden = !shown.length;
    if (!shown.length) return;

    // Texto marcado
    var marked = {};
    shown.forEach(function (h) { marked[h.i] = h; });
    var pre = el.marcado;
    pre.textContent = '';
    var buffer = '';
    result.cps.forEach(function (ch, i) {
      var h = marked[i];
      if (!h) { buffer += ch; return; }
      if (buffer) { pre.appendChild(document.createTextNode(buffer)); buffer = ''; }
      var mark = document.createElement('mark');
      mark.title = hex(h.cp) + ' ' + h.info.name;
      mark.textContent = h.info.cat === 'tipografico' ? ch : '⟦' + (h.info.cat === 'comum' ? h.info.name.split(' ')[0] : hex(h.cp)) + '⟧';
      pre.appendChild(mark);
      if (h.cp === 10) buffer = '\n';
    });
    if (buffer) pre.appendChild(document.createTextNode(buffer));

    // Resumo por tipo
    var groups = {};
    shown.forEach(function (h) {
      if (!groups[h.cp]) groups[h.cp] = { h: h, n: 0 };
      groups[h.cp].n++;
    });
    el.resumo.textContent = '';
    Object.keys(groups).map(function (k) { return groups[k]; }).sort(function (a, b) { return b.n - a.n; }).forEach(function (g) {
      var tr = document.createElement('tr');
      cell(tr, hex(g.h.cp)).style.whiteSpace = 'nowrap';
      cell(tr, g.h.info.name);
      cell(tr, number.format(g.n));
      cell(tr, WHY[g.h.info.cat]);
      el.resumo.appendChild(tr);
    });

    // Posições
    el.posicoes.textContent = '';
    shown.slice(0, MAX_ROWS).forEach(function (h) {
      var tr = document.createElement('tr');
      cell(tr, h.line + ':' + h.col);
      cell(tr, hex(h.cp));
      cell(tr, h.info.name);
      el.posicoes.appendChild(tr);
    });
    el['posicoes-nota'].textContent = shown.length > MAX_ROWS ? 'Mostrando as primeiras ' + MAX_ROWS + ' de ' + number.format(shown.length) + ' ocorrências. A coluna conta caracteres Unicode, não bytes.' : 'A coluna conta caracteres Unicode, não bytes.';

    el.resultado.value = clean(result.cps, cleanHits, el['trocar-tipograficos'].checked);
  }

  text.addEventListener('input', render);
  el['mostrar-comuns'].addEventListener('change', render);
  el['trocar-tipograficos'].addEventListener('change', render);
  el.limpar.addEventListener('click', function () {
    text.value = '';
    render();
    text.focus();
  });
  render();
})();
