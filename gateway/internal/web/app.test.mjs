import test from 'node:test';
import assert from 'node:assert/strict';
import { summarizeReports, reportPresentation } from './app.mjs';

test('summary distinguishes rejected work, pending checks and technical failures', () => {
  // Arrange
  const reports = [
    { status: 'completed', success: true },
    { status: 'completed', success: false },
    { status: 'pending', success: false },
    { status: 'failed', success: false },
  ];

  // Act
  const summary = summarizeReports(reports);

  // Assert
  assert.deepEqual(summary, { total: 4, passed: 1, rejected: 1, pending: 1, failed: 1 });
});

test('empty assignment has zero counts', () => {
  // Arrange
  const reports = [];

  // Act
  const summary = summarizeReports(reports);

  // Assert
  assert.deepEqual(summary, { total: 0, passed: 0, rejected: 0, pending: 0, failed: 0 });
});

for (const status of ['pending', 'failed']) {
  test(`${status} has no check result even when success is false`, () => {
    // Arrange
    const report = { status, success: false };

    // Act
    const presentation = reportPresentation(report);

    // Assert
    assert.equal(presentation.resultClass, 'unknown');
    assert.equal(presentation.statusClass, status);
  });
}

for (const success of [true, false]) {
  test(`completed check displays success=${success}`, () => {
    // Arrange
    const report = { status: 'completed', success };

    // Act
    const presentation = reportPresentation(report);

    // Assert
    assert.equal(presentation.resultClass, success ? 'pass' : 'reject');
    assert.equal(presentation.status, 'Завершена');
  });
}
