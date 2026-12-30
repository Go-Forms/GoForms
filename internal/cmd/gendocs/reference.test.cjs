// No npm install, browser or web server is required for these checks.
const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const site = path.resolve(__dirname, '../../../site');
const scope = vm.createContext({window: {}});
for (const name of ['api-data.js', 'reference-index.js']) {
  vm.runInContext(fs.readFileSync(path.join(site, name), 'utf8'), scope, {filename: name});
}
const api = scope.window.GoFormsAPI;
const index = scope.createReference(api);

test('every page offers a real example and every example can be opened', () => {
  const reachable = new Set();
  for (const [name, ids] of Object.entries(index.examplesByType)) {
    assert.ok(ids.length, name);
    for (const id of ids) {
      assert.ok(index.valid('recipe/' + id), name + ' -> ' + id);
      reachable.add(id);
    }
  }
  assert.equal(reachable.size, Object.keys(api.examples).length);
  for (const [alias, href] of index.equivalents) assert.ok(index.valid(href), alias);
});

test('direct links resolve through promoted fields without shadowing overrides', () => {
  assert.equal(index.membersByType.Button.get('Click').owner, 'ControlEvents');
  assert.equal(index.membersByType.Panel.get('SetBounds').owner, 'Panel');
  assert.equal(index.membersByType.Form.get('Closing').arg, '*CancelEventArgs');
  assert.equal(index.membersByType.MenuItem.get('Click').arg, 'EventArgs');
  for (const [name, members] of Object.entries(index.membersByType)) {
    for (const key of members.keys()) assert.ok(index.valid(name + '.' + key));
  }
  for (const bad of ['toString', '__proto__', 'Button.none', 'Form.Text.A', 'recipe/constructor']) {
    assert.equal(index.valid(bad), false, bad);
  }
});

test('common tasks, Go and WinForms names appear as the first result', () => {
  const cases = {
    'System.Windows.Forms.Button.Click': 'Button.Click',
    'GoForms.NewTextBox()': 'TextBox.NewTextBox',
    'Controls.Add': 'Form.AddControl',
    'ListBox.Items.Add': 'ListBox.AddItem',
    'ComboBox.Items.AddRange': 'ComboBox.AddItems',
    'Rows.AddRange': 'DataGridView.AddRows',
    'добавить строки': 'DataGridView.AddRows',
    'кнопка': 'Button',
    'таблица': 'DataGridView',
    'валидация': 'recipe/BindingSource_validation',
    'быстро': 'recipe/DataGridView_batch',
    'TextBox.KeyPress': 'TextBox.KeyPress'
  };
  for (const [q, href] of Object.entries(cases)) {
    const results = index.search(q);
    assert.equal(results[0]?.href, href, q);
    assert.equal(new Set(results.map(r => r.href)).size, results.length);
    assert.ok(results.every(r => index.valid(r.href)));
  }
  assert.equal(index.search('  ').length, 0);
});

test('member examples use the actual receiver and link to runnable programs', () => {
  for (const [member, ids] of Object.entries(api.usage)) {
    assert.ok(index.valid(member), member);
    assert.equal(new Set(ids).size, ids.length, member);
    for (const id of ids) assert.ok(index.valid('recipe/' + id), id);
  }
  assert.equal(index.memberExamples('DataGridView','BeginUpdate')[0], 'DataGridView_batch');
  assert.equal(index.memberExamples('ListView','AddRows')[0], 'ListView_batch');
  assert.equal(index.memberExamples('Button','Click')[0], 'Button');
  assert.equal(index.memberExamples('Package','ShowMessageBox')[0], 'ShowMessageBox');
  assert.ok(!index.memberExamples('MenuItem','Click').includes('Button'));
  assert.ok(!index.memberExamples('DataGridView','AddRows').includes('ListView_batch'));
});

test('offline links, section anchors and CLI examples resolve in the checkout', t => {
  const root = path.dirname(site);
  const pages = new Map();
  function readPage(file) {
    const source = fs.readFileSync(file, 'utf8');
    const ids = new Set([...source.matchAll(/\bid="([^"]+)"/g)].map(m => m[1]));
    if (file.endsWith('.md')) {
      for (const [, heading] of source.matchAll(/^#{1,6}\s+(.+)$/gm)) {
        ids.add(heading.trim().toLowerCase().replace(/[^\p{L}\p{N} _-]/gu, '').replaceAll(' ', '-'));
      }
      const fences = source.match(/^ *\x60{3}/gm) || [];
      assert.equal(fences.length % 2, 0, 'unclosed code fence in ' + file);
    }
    pages.set(file, {source, ids});
  }
  readPage(path.join(root, 'README.md'));
  for (const folder of ['site', 'docs', 'examples']) {
    const dir = path.join(root, folder);
    for (const name of fs.readdirSync(dir, {recursive: true})) {
      if (/\.(html|md)$/.test(name)) readPage(path.join(dir, name));
    }
  }

  let links = 0;
  for (const [file, {source}] of pages) {
    const refs = [...source.matchAll(/\b(?:href|src|poster)="([^"]+)"/g)].map(m => m[1]);
    for (const [, list] of source.matchAll(/\bsrcset="([^"]+)"/g)) {
      for (const entry of list.split(',')) refs.push(entry.trim().split(/\s+/)[0]);
    }
    if (file.endsWith('.md')) {
      for (const [, ref] of source.matchAll(/\]\(([^\s)]+)\)/g)) refs.push(ref);
    }
    for (const ref of refs) {
      if (/^(?:[a-z][\w+.-]*:|\/\/)/i.test(ref)) continue;
      const [address, anchor] = ref.split('#');
      const name = decodeURIComponent(address.split('?')[0]);
      let target = name ? path.resolve(path.dirname(file), name) : file;
      const context = path.relative(root, file) + ' -> ' + ref;
      assert.ok(target.startsWith(root + path.sep) || target === root, context);
      assert.ok(fs.existsSync(target), context);
      if (fs.statSync(target).isDirectory()) {
        target = path.join(target, file.endsWith('.md') ? 'README.md' : 'index.html');
        assert.ok(fs.existsSync(target), context);
      }
      if (anchor && pages.has(target)) {
        const id = decodeURIComponent(anchor);
        assert.ok(pages.get(target).ids.has(id) ||
          (target === path.join(site, 'ru', 'reference.html') && index.valid(id)), context);
      }
      links++;
    }
    for (const [, id] of source.matchAll(/cmd\/goforms example ([A-Za-z]\w*)/g)) {
      assert.ok(index.valid('recipe/' + id), path.relative(root, file) + ' -> ' + id);
    }
  }
  t.diagnostic(pages.size + ' pages, ' + links + ' local links');
});
