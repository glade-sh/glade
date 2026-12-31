export interface GladeRunSummary {
  total: number;
  passed: number;
  failed: number;
  skipped: number;
  compileErrors: number;
  runtimeErrors: number;
  unsupported: number;
  errors: number;
  durationMs: number;
  excludedClasses?: number;
  coverageGateFailed?: boolean;
}

export interface GladeTestCase {
  name?: string;
  className?: string;
  methodName?: string;
  reason?: string;
  status: "pass" | "fail" | "skipped" | "compile_error" | "runtime_error" | "unsupported";
  durationMs?: number;
  problem?: {
    type?: string;
    message: string;
    detail?: string;
    hint?: string;
    stack?: Array<{ symbol?: string; file?: string; line?: number; column?: number }>;
  };
}

export interface GladeTestSuite {
  name: string;
  durationMs?: number;
  cases: GladeTestCase[];
}

export interface GladeTestRun {
  commandExitCode?: number;
  excludedClasses?: Array<{ className: string; message: string }>;
  name?: string;
  durationMs?: number;
  summary: GladeRunSummary;
  suites: GladeTestSuite[];
}
