export function summarizeReports(reports) {
  const summary = { total: reports.length, passed: 0, rejected: 0, pending: 0, failed: 0 };

  for (const report of reports) {
    if (report.status === 'completed') {
      if (report.success === true) summary.passed++;
      else summary.rejected++;
    } else if (report.status === 'pending') {
      summary.pending++;
    } else if (report.status === 'failed') {
      summary.failed++;
    }
  }
  return summary;
}

export function reportPresentation(report) {
  if (report.status === 'pending') {
    return { status: 'Ожидает', statusClass: 'pending', result: 'Ещё нет', resultClass: 'unknown' };
  }
  if (report.status === 'failed') {
    return { status: 'Сбой', statusClass: 'failed', result: 'Нет результата', resultClass: 'unknown' };
  }
  if (report.status === 'completed') {
    return {
      status: 'Завершена', statusClass: 'completed',
      result: report.success === true ? '✓ Пройдена' : '× Не пройдена',
      resultClass: report.success === true ? 'pass' : 'reject',
    };
  }
  return { status: 'Неизвестен', statusClass: '', result: 'Нет результата', resultClass: 'unknown' };
}

const detailTranslations = {
  'passed': 'Проверка пройдена',
  'artifact is empty': 'Файл пустой',
  'failed to fetch artifact': 'Не удалось получить файл',
  'failed to read artifact': 'Не удалось прочитать файл',
  'failed to read store response': 'Не удалось прочитать ответ хранилища',
};

function initialize() {
  const form = document.getElementById('assignment-form');
  const input = document.getElementById('assignment');
  const button = document.getElementById('load-button');
  const buttonText = document.getElementById('button-text');
  const state = document.getElementById('state');
  const table = document.getElementById('table-container');
  const rows = document.getElementById('report-rows');
  const counter = document.getElementById('report-count');
  const caption = document.getElementById('reports-caption');
  const dialog = document.getElementById('report-dialog');
  const reportContent = document.getElementById('report-content');
  const dateFormat = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'short', timeStyle: 'short' });
  let reportController;

  document.getElementById('close-report').addEventListener('click', () => dialog.close());
  dialog.addEventListener('close', () => reportController?.abort());

  function formatDate(value) {
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? '—' : dateFormat.format(date);
  }

  async function openReport(submissionID) {
    reportController?.abort();
    const controller = new AbortController();
    reportController = controller;
    reportContent.textContent = 'Загружаем полный отчёт…';
    dialog.showModal();

    try {
      const response = await fetch(`/reports/${encodeURIComponent(submissionID)}`, {
        headers: { Accept: 'application/json' },
        signal: AbortSignal.any([controller.signal, AbortSignal.timeout(15000)]),
      });
      if (!response.ok) {
        if (response.status === 404) throw new Error('Этот отчёт не найден. Обновите список сдач.');
        throw new Error('Не удалось получить отчёт. Попробуйте ещё раз позже.');
      }

      const report = await response.json();
      if (!report || typeof report.submission_id !== 'string') {
        throw new Error('Сервис вернул некорректный отчёт.');
      }
      if (controller.signal.aborted) return;

      const presentation = reportPresentation(report);
      const result = document.createElement('p');
      result.className = `report-result result ${presentation.resultClass}`;
      result.textContent = presentation.result;

      const fields = document.createElement('dl');
      fields.className = 'report-fields';
      const values = [
        ['Студент', report.student_name],
        ['Задание', report.assignment],
        ['Статус проверки', `${presentation.status} (${report.status})`],
        ['Детали', detailTranslations[report.details] || report.details],
        ['Время сдачи', formatDate(report.created_at)],
        ['Обновлён', formatDate(report.updated_at)],
        ['ID сдачи', report.submission_id],
        ['ID артефакта', report.artifact_id],
      ];
      for (const [label, value] of values) {
        const term = document.createElement('dt');
        term.textContent = label;
        const description = document.createElement('dd');
        description.textContent = value || '—';
        fields.append(term, description);
      }

      const jsonLink = document.createElement('a');
      jsonLink.href = `/reports/${encodeURIComponent(submissionID)}`;
      jsonLink.download = `report-${submissionID}.json`;
      jsonLink.className = 'download';
      jsonLink.textContent = 'Скачать отчёт в JSON';
      reportContent.replaceChildren(result, fields, jsonLink);
    } catch (error) {
      if (controller.signal.aborted) return;
      reportContent.textContent = error.name === 'TimeoutError'
        ? 'Сервис не ответил вовремя. Закройте окно и попробуйте ещё раз.'
        : error instanceof TypeError ? 'Не удалось подключиться к серверу.' : error.message;
    }
  }

  function showState(title, message, error = false) {
    state.hidden = false;
    state.classList.toggle('error', error);
    document.getElementById('state-title').textContent = title;
    document.getElementById('state-message').textContent = message;
    table.hidden = true;
  }

  function setSummary(summary) {
    for (const key of ['total', 'passed', 'rejected', 'pending', 'failed']) {
      document.getElementById(`${key}-count`).textContent = summary ? summary[key] : '—';
    }
  }

  function cell(parent, text, className = '') {
    const element = document.createElement('td');
    element.textContent = text;
    element.className = className;
    parent.append(element);
    return element;
  }

  function renderReports(reports) {
    rows.replaceChildren();

    for (const report of [...reports].sort((a, b) => Date.parse(b.created_at) - Date.parse(a.created_at))) {
      const row = document.createElement('tr');
      const student = cell(row, '');
      const name = document.createElement('span');
      name.className = 'student-name';
      name.textContent = report.student_name || 'Имя не указано';
      const id = document.createElement('span');
      id.className = 'submission-id';
      id.textContent = `#${(report.submission_id || '').slice(0, 8)}`;
      id.title = report.submission_id || '';
      student.append(name, id);

      cell(row, formatDate(report.created_at), 'date');

      const presentation = reportPresentation(report);
      const badge = document.createElement('span');
      badge.className = `badge ${presentation.statusClass}`;
      badge.textContent = presentation.status;
      cell(row, '').append(badge);
      cell(row, presentation.result, `result ${presentation.resultClass}`);
      cell(row, detailTranslations[report.details] || report.details || '—', 'details');

      const file = cell(row, '—');
      if (report.artifact_id) {
        const link = document.createElement('a');
        link.href = `/artifacts/${encodeURIComponent(report.artifact_id)}`;
        link.textContent = 'Скачать';
        link.className = 'download';
        link.setAttribute('download', report.artifact_id);
        file.replaceChildren(link);
      }

      const reportCell = cell(row, '—');
      if (report.submission_id) {
        const openButton = document.createElement('button');
        openButton.type = 'button';
        openButton.className = 'secondary-button';
        openButton.textContent = 'Открыть';
        openButton.setAttribute('aria-label', `Открыть отчёт: ${report.student_name || report.submission_id}`);
        openButton.addEventListener('click', () => openReport(report.submission_id));
        reportCell.replaceChildren(openButton);
      }
      rows.append(row);
    }
  }

  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    const assignment = input.value.trim();
    if (!assignment || button.disabled) return;

    button.disabled = true;
    buttonText.textContent = 'Загрузка…';
    form.setAttribute('aria-busy', 'true');
    counter.hidden = true;
    setSummary(null);
    showState('Загружаем отчёты', 'Получаем результаты проверки задания.');
    caption.textContent = `Задание: ${assignment}`;

    try {
      const response = await fetch(`/assignments/${encodeURIComponent(assignment)}/reports`, {
        headers: { Accept: 'application/json' },
        signal: AbortSignal.timeout(15000),
      });
      if (!response.ok) {
        if (response.status >= 500) throw new Error('Сервис отчётов сейчас недоступен. Попробуйте ещё раз позже.');
        throw new Error((await response.text()).trim() || `Ошибка запроса: ${response.status}`);
      }

      const reports = await response.json();
      if (!Array.isArray(reports) || reports.some((report) => !report || typeof report !== 'object')) {
        throw new Error('Не удалось прочитать список отчётов. Попробуйте ещё раз.');
      }

      setSummary(summarizeReports(reports));
      caption.textContent = `Задание: ${assignment} · Сдач: ${reports.length}`;
      counter.textContent = `Сдач: ${reports.length}`;
      counter.hidden = false;
      const pageURL = new URL(window.location.href);
      pageURL.searchParams.set('assignment', assignment);
      window.history.replaceState(null, '', pageURL);

      if (reports.length === 0) {
        showState('Сдач пока нет', `По заданию «${assignment}» пока не найдено отчётов. Проверьте название задания.`);
      } else {
        renderReports(reports);
        state.hidden = true;
        table.hidden = false;
      }
    } catch (error) {
      const timedOut = error.name === 'TimeoutError';
      const message = timedOut ? 'Сервис не ответил вовремя. Попробуйте ещё раз.'
        : error instanceof TypeError ? 'Не удалось подключиться к серверу. Проверьте соединение и повторите запрос.'
        : error.message;
      showState('Не удалось загрузить отчёты', message, true);
    } finally {
      button.disabled = false;
      buttonText.textContent = 'Показать отчёты';
      form.removeAttribute('aria-busy');
    }
  });

  const initialAssignment = new URL(window.location.href).searchParams.get('assignment');
  if (initialAssignment) {
    input.value = initialAssignment;
    form.requestSubmit();
  }
}

if (typeof document !== 'undefined') initialize();
