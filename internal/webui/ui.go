package webui

const indexHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>GoAdminX Web</title>
  <style>
    :root {
      color-scheme: light;
      --ink: #18212f;
      --muted: #5b6575;
      --line: #d8dee8;
      --panel: #ffffff;
      --soft: #f5f7fa;
      --accent: #146b5f;
      --accent-ink: #ffffff;
      --warn: #a04718;
      font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
    }
    * { box-sizing: border-box; }
    body { margin: 0; background: var(--soft); color: var(--ink); }
    header { min-height: 72px; display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 18px 24px; border-bottom: 1px solid var(--line); background: #fff; }
    h1 { margin: 0; font-size: 20px; letter-spacing: 0; }
    main { display: grid; grid-template-columns: minmax(220px, 280px) minmax(0, 1fr); min-height: calc(100vh - 72px); }
    nav { border-right: 1px solid var(--line); background: #fff; padding: 12px; }
    button, input, select { font: inherit; }
    .command { width: 100%; border: 0; border-radius: 6px; background: transparent; color: var(--ink); display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 10px 12px; cursor: pointer; text-align: left; }
    .command:hover, .command.active { background: #edf3f1; }
    .workspace { padding: 22px; display: grid; gap: 16px; align-content: start; }
    .surface { background: var(--panel); border: 1px solid var(--line); border-radius: 8px; padding: 16px; }
    .grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; }
    label { display: grid; gap: 6px; color: var(--muted); font-size: 13px; }
    input, select { min-height: 38px; border: 1px solid var(--line); border-radius: 6px; padding: 8px 10px; color: var(--ink); background: #fff; }
    input[type="checkbox"] { min-height: auto; width: 18px; height: 18px; padding: 0; }
    .check { grid-template-columns: 18px 1fr; align-items: center; color: var(--ink); }
    .actions { display: flex; gap: 10px; flex-wrap: wrap; align-items: center; }
    .primary { border: 0; border-radius: 6px; background: var(--accent); color: var(--accent-ink); min-height: 38px; padding: 0 14px; cursor: pointer; }
    .secondary { border: 1px solid var(--line); border-radius: 6px; background: #fff; color: var(--ink); min-height: 38px; padding: 0 14px; cursor: pointer; }
    .confirm { color: var(--warn); display: none; }
    .confirm.show { display: inline-grid; grid-template-columns: 18px 1fr; align-items: center; gap: 8px; }
    code { display: block; white-space: pre-wrap; word-break: break-word; background: #111827; color: #e5e7eb; border-radius: 6px; padding: 12px; min-height: 45px; }
    pre { margin: 0; min-height: 180px; max-height: 45vh; overflow: auto; background: #0f172a; color: #dbeafe; border-radius: 6px; padding: 12px; }
    .meta { color: var(--muted); font-size: 13px; margin: 4px 0 0; }
    @media (max-width: 760px) {
      header { align-items: flex-start; flex-direction: column; }
      main { grid-template-columns: 1fr; }
      nav { border-right: 0; border-bottom: 1px solid var(--line); display: flex; overflow-x: auto; }
      .command { min-width: 180px; }
      .grid { grid-template-columns: 1fr; }
    }
  </style>
</head>
<body>
  <header>
    <div>
      <h1>GoAdminX Web</h1>
      <p class="meta" id="selectedMeta"></p>
    </div>
    <div class="actions">
      <button class="secondary" id="copyButton" type="button">Copy</button>
      <button class="primary" id="runButton" type="button">Run</button>
    </div>
  </header>
  <main>
    <nav id="commands"></nav>
    <section class="workspace">
      <form class="surface" id="commandForm"></form>
      <section class="surface">
        <code id="equivalent">gox</code>
      </section>
      <section class="surface">
        <label class="confirm" id="confirmWrap"><input type="checkbox" id="confirmBox"> Confirm file or database changes</label>
        <pre id="logs"></pre>
      </section>
    </section>
  </main>
  <script>
    let schema = [];
    let selected = null;
    const values = {};
    const commandsNode = document.getElementById('commands');
    const formNode = document.getElementById('commandForm');
    const equivalentNode = document.getElementById('equivalent');
    const logsNode = document.getElementById('logs');
    const metaNode = document.getElementById('selectedMeta');
    const confirmWrap = document.getElementById('confirmWrap');
    const confirmBox = document.getElementById('confirmBox');

    fetch('/api/schema').then(r => r.json()).then(data => {
      schema = data.commands;
      selected = schema[0];
      renderCommands();
      renderForm();
      buildCommand();
    });

    function renderCommands() {
      commandsNode.innerHTML = '';
      schema.forEach(command => {
        const button = document.createElement('button');
        button.type = 'button';
        button.className = 'command' + (selected.id === command.id ? ' active' : '');
        button.textContent = command.label;
        button.onclick = () => { selected = command; renderCommands(); renderForm(); buildCommand(); };
        commandsNode.appendChild(button);
      });
    }

    function renderForm() {
      formNode.innerHTML = '';
      metaNode.textContent = selected.description;
      const grid = document.createElement('div');
      grid.className = 'grid';
      [...(selected.arguments || []), ...(selected.options || [])].forEach(field => {
        const label = document.createElement('label');
        if (field.type === 'bool') {
          label.className = 'check';
          const input = document.createElement('input');
          input.type = 'checkbox';
          input.name = field.name;
          input.checked = values[field.name] ? values[field.name] === 'true' : field.default === 'true';
          input.onchange = () => { values[field.name] = input.checked ? 'true' : 'false'; buildCommand(); };
          label.appendChild(input);
          label.appendChild(document.createTextNode(field.label));
        } else {
          label.textContent = field.label;
          const input = field.type === 'select' ? document.createElement('select') : document.createElement('input');
          input.name = field.name;
          if (field.type === 'select') {
            (field.choices || []).forEach(choice => {
              const option = document.createElement('option');
              option.value = choice;
              option.textContent = choice || 'all';
              input.appendChild(option);
            });
          }
          input.value = values[field.name] || field.default || '';
          input.placeholder = field.placeholder || '';
          input.oninput = () => { values[field.name] = input.value; buildCommand(); };
          label.appendChild(input);
        }
        grid.appendChild(label);
      });
      formNode.appendChild(grid);
    }

    function requestPayload(confirmed) {
      return { command_id: selected.id, values, confirmed };
    }

    function buildCommand() {
      fetch('/api/command', { method: 'POST', body: JSON.stringify(requestPayload(false)) })
        .then(r => r.json())
        .then(data => {
          equivalentNode.textContent = data.command || data.error;
          confirmWrap.classList.toggle('show', !!data.requires_confirmation);
        });
    }

    document.getElementById('copyButton').onclick = () => navigator.clipboard.writeText(equivalentNode.textContent);
    document.getElementById('runButton').onclick = () => {
      logsNode.textContent = '';
      fetch('/api/run', { method: 'POST', body: JSON.stringify(requestPayload(confirmBox.checked)) })
        .then(response => {
          if (response.status === 409) {
            logsNode.textContent = 'Confirmation required.';
            return;
          }
          const reader = response.body.getReader();
          const decoder = new TextDecoder();
          function read() {
            reader.read().then(({ done, value }) => {
              if (done) return;
              const chunk = decoder.decode(value);
              chunk.split('\n').filter(line => line.startsWith('data: ')).forEach(line => {
                try {
                  const event = JSON.parse(line.slice(6));
                  logsNode.textContent += (event.message || event.command || JSON.stringify(event)) + '\n';
                } catch (_) {}
              });
              logsNode.scrollTop = logsNode.scrollHeight;
              read();
            });
          }
          read();
        });
    };
  </script>
</body>
</html>`
