// Contador de caracteres: visíveis (grafemas), bytes UTF-8 e code points Unicode
(function () {
  var text = document.getElementById('texto');
  if (!text) return;
  var out = {};
  ['visiveis', 'sem-espacos', 'bytes', 'codepoints', 'palavras', 'linhas'].forEach(function (id) {
    out[id] = document.getElementById(id);
  });
  var segmenter = typeof Intl !== 'undefined' && Intl.Segmenter ? new Intl.Segmenter(undefined, { granularity: 'grapheme' }) : null;
  var encoder = new TextEncoder();
  var number = new Intl.NumberFormat('pt-BR');

  // Sem Intl.Segmenter (navegadores antigos), cai para code points
  function graphemes(str) {
    if (segmenter) return Array.from(segmenter.segment(str), function (s) { return s.segment; });
    return Array.from(str);
  }

  function set(id, value) { out[id].textContent = number.format(value); }

  function update() {
    var str = text.value;
    var all = graphemes(str);
    set('visiveis', all.length);
    set('sem-espacos', all.filter(function (g) { return !/^\s+$/.test(g); }).length);
    set('bytes', encoder.encode(str).length);
    set('codepoints', Array.from(str).length);
    var words = str.trim();
    set('palavras', words ? words.split(/\s+/).length : 0);
    set('linhas', str ? str.split(/\r\n|\r|\n/).length : 0);
  }

  text.addEventListener('input', update);
  document.getElementById('limpar').addEventListener('click', function () {
    text.value = '';
    update();
    text.focus();
  });
  update();
})();
