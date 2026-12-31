import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import {
  BookOpen,
  Boxes,
  CheckCircle2,
  ChevronRight,
  CircleAlert,
  CircleDashed,
  Command,
  Copy,
  Database,
  ExternalLink,
  FileCode2,
  Folder,
  FolderOpen,
  FolderTree,
  Moon,
  Play,
  Plus,
  RefreshCcw,
  RotateCcw,
  Save,
  Search,
  ShieldCheck,
  Sun,
  Trash2,
  Zap,
} from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { ScrollArea } from "@/components/ui/scroll-area"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { CodeEditor } from "@/components/CodeEditor"
import { apiResponseError, friendlyErrorMessage, isConflict } from "@/lib/api-error"
import {
  canonicalPlaygroundURL,
  parsePlaygroundURL,
  replacePlaygroundURL,
  type PlaygroundSurface,
} from "@/lib/playground-url"
import { cn } from "@/lib/utils"
import { applySavedContent, pathsToSaveBeforeRun, shouldApplyRunResult } from "@/lib/save-state"
import {
  defaultOpenFolderPaths,
  sourceFileIconName,
  workspaceSidebarGroups,
  type WorkspaceTreeNode,
} from "@/lib/workspace-files"

const API_BASE = "/playground/api/"

type WorkspaceFile = {
  path: string
  kind: "class" | "trigger" | "anonymous" | "data" | "metadata" | "other"
  version: number
  size: number
  readOnly?: boolean
}

type WorkspaceMetadata = {
  id: string
  root: string
  projectRoot: string
  exampleId?: string
  files: WorkspaceFile[]
  anonymousBody?: string
  workspaceHash?: string
  limitMode?: string
  dbPath?: string
  policy?: PlaygroundPolicy
}

type PlaygroundPolicy = {
  public: boolean
  runMode: "scratch" | "selectable"
  limitMode: string
  runTimeoutMs?: number
  ratePerMinute?: number
  maxWorkspaceFiles?: number
  maxWorkspaceBytes?: number
  limitCaps?: Record<string, number>
}

type ExampleProject = {
  id: string
  name: string
  description: string
  tags?: string[]
  fileCount: number
  source?: "builtin" | "local"
  path?: string
}

type FileSaveResponse = {
  file: WorkspaceFile
  workspaceHash: string
}

type Diagnostic = {
  severity: string
  message: string
  line?: number
  column?: number
}

type VarResult = {
  name: string
  type?: string
  value: unknown
}

type OrgDiff = {
  object: string
  inserted: number
  updated: number
  deleted: number
  insertedIds?: string[]
}

type RunResult = {
  runId: string
  cacheHit: boolean
  status: string
  compileMs: number
  executeMs: number
  diagnostics?: Diagnostic[]
  logs?: string[]
  vars?: VarResult[]
  limits?: Record<string, number>
  trace?: unknown[]
  orgDiff?: OrgDiff[]
  errorMessage?: string
  startedAt?: string
}

type DatabaseSnapshot = {
  revision?: number
  objects: DatabaseObject[]
}

type DatabaseObject = {
  name: string
  label?: string
  kind: DatabaseObjectKind
  keyPrefix?: string
  columns: string[]
  recordCount: number
  rows: DatabaseRow[]
}

type DatabaseObjectKind = "all" | "standard" | "custom" | "system" | "custom_metadata" | "custom_setting"

type DatabaseRow = {
  id: string
  fields: Record<string, unknown>
}

async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const response = await fetch(API_BASE + path, {
    ...init,
    headers: {
      ...(init.body ? { "Content-Type": "application/json" } : {}),
      ...init.headers,
    },
  })
  const text = await response.text()
  let body: unknown = {}
  try {
    body = text ? JSON.parse(text) : {}
  } catch {
    body = { error: text }
  }
  if (!response.ok) {
    throw apiResponseError(response, body)
  }
  return body as T
}

async function requireReady() {
  const response = await fetch("/readyz", { cache: "no-store" })
  const text = await response.text()
  let body: unknown = {}
  try {
    body = text ? JSON.parse(text) : {}
  } catch {
    body = {}
  }
  if (!response.ok) throw apiResponseError(response, body)
}

async function readWorkspaceFile(path: string) {
  const response = await fetch("/" + path)
  if (!response.ok) {
    throw new Error(`could not read ${path}`)
  }
  return response.text()
}

function fileName(path: string) {
  return path.split("/").pop() ?? path
}

function shortHash(hash?: string) {
  if (!hash) return "-"
  return hash.length > 18 ? `${hash.slice(0, 16)}...` : hash
}

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  const kilobytes = bytes / 1024
  if (kilobytes < 1024) return `${Math.round(kilobytes)} KB`
  return `${Math.round((kilobytes / 1024) * 10) / 10} MB`
}

export function formatTimeout(milliseconds: number) {
  if (milliseconds < 1000) return `${milliseconds}ms`
  if (milliseconds % 1000 === 0) return `${milliseconds / 1000}s`
  return `${Number((milliseconds / 1000).toFixed(3))}s`
}

function valuePreview(value: unknown) {
  if (value == null) return ""
  if (typeof value === "string") return value
  try {
    return JSON.stringify(value)
  } catch {
    return String(value)
  }
}

export function limitUsagePreview(key: string, value: number, caps: Record<string, number>) {
  return Object.prototype.hasOwnProperty.call(caps, key) ? `${value} / ${caps[key]}` : value
}

function statusVariant(status: string): "success" | "warning" | "danger" | "outline" {
  if (status === "Pass" || status === "pass") return "success"
  if (status === "Running" || status === "Loading" || status === "Saving" || status === "Deleting") return "warning"
  if (status === "Error" || status.includes("error")) return "danger"
  return "outline"
}

function currentPlaygroundURL() {
  if (typeof window === "undefined") return { surface: "apex" as const }
  return parsePlaygroundURL(window.location.href)
}

export function resolveInitialExample(linked: string, availableIds: string[]) {
  const linkedExists = Boolean(linked && availableIds.includes(linked))
  const initial = linkedExists ? linked : availableIds[0] || ""
  const problem =
    linked && !linkedExists
      ? initial
        ? `Example “${linked}” was not found. Showing the first available example instead.`
        : `Example “${linked}” was not found, and no built-in examples are available.`
      : ""
  return { initial, problem, clearProblemOnLoad: !problem }
}

export function databaseIsShown(view: { surface: string; advanced: boolean; resultTab: string }) {
  return view.surface === "apex" && view.advanced && view.resultTab === "database"
}

export function resultDefaultTab(result: RunResult | null, problemMessage = "") {
  if (
    problemMessage ||
    (result?.status && result.status !== "pass") ||
    (result?.diagnostics?.length ?? 0) > 0 ||
    result?.errorMessage
  ) {
    return "problems"
  }
  if ((result?.logs?.length ?? 0) > 0) return "logs"
  if ((result?.vars?.length ?? 0) > 0) return "vars"
  if (Object.keys(result?.limits ?? {}).length > 0) return "limits"
  if ((result?.orgDiff?.length ?? 0) > 0) return "orgDiff"
  return "logs"
}

const databaseKindFilters: { value: DatabaseObjectKind; label: string }[] = [
  { value: "all", label: "All" },
  { value: "standard", label: "Standard SObjects" },
  { value: "custom", label: "Custom SObjects" },
  { value: "system", label: "System records" },
  { value: "custom_metadata", label: "Custom metadata" },
  { value: "custom_setting", label: "Custom settings" },
]

function EmptyState({
  title,
  description,
  action,
}: {
  title: string
  description: string
  action?: { label: string; onClick: () => void }
}) {
  return (
    <div className="empty-state">
      <CircleDashed className="size-5 text-primary" />
      <strong>{title}</strong>
      <p>{description}</p>
      {action ? (
        <Button size="sm" variant="outline" onClick={action.onClick}>
          {action.label}
        </Button>
      ) : null}
    </div>
  )
}

const surfaceGuides = {
  visualforce: {
    title: "Preview a Visualforce page locally",
    description:
      "Visualforce uses Glade’s project renderer and controller runtime. Run it locally, then open the printed URL; it is not an Apex run inside this browser workbench.",
    command: "glade dev vf --project .",
    href: "https://glade.sh/guide/workflows/visualforce-preview",
  },
  lwc: {
    title: "Open the local LWC shell",
    description:
      "LWC uses Glade’s Lightning-style project shell and compiled bundle assets. It is a separate local preview, not an emulated component in this Apex workbench.",
    command: "glade dev lwc --project . --open",
    href: "https://glade.sh/guide/workflows/lwc-preview",
  },
} as const

function SurfaceGuide({ surface }: { surface: Exclude<PlaygroundSurface, "apex"> }) {
  const guide = surfaceGuides[surface]
  const label = surface === "lwc" ? "LWC" : "Visualforce"
  return (
    <main className="surface-guide-wrap">
      <section className="pane surface-guide" aria-labelledby={`${surface}-guide-title`}>
        <div className="surface-guide-icon">
          <FileCode2 />
        </div>
        <Badge variant="outline">Local preview</Badge>
        <h2 id={`${surface}-guide-title`}>{guide.title}</h2>
        <p>{guide.description}</p>
        <div className="surface-command" aria-label={`${label} launch command`}>
          <code>{guide.command}</code>
        </div>
        <Button asChild>
          <a href={guide.href} target="_blank" rel="noreferrer">
            Open {label} guide
            <ExternalLink />
          </a>
        </Button>
        <span className="surface-boundary">Requires a local Salesforce DX project. Hosted Salesforce behavior still needs final validation.</span>
      </section>
    </main>
  )
}

export type SourceTabFile = {
  path: string
  kind: "class" | "trigger" | "anonymous" | "data" | "metadata" | "other"
  readOnly?: boolean
}

type SourceTabState = {
  sourcePath: string
  activePath: string
  sourceTabs: string[]
}

type SourceTabItem = {
  path: string
  name: string
  kind: WorkspaceFile["kind"]
  active: boolean
  dirty: boolean
  readOnly: boolean
  canClose: boolean
}

function isSourceEditorFile(file: SourceTabFile) {
  return file.kind === "class" || file.kind === "trigger" || file.kind === "metadata"
}

export function openSourceTab(state: SourceTabState, path: string): SourceTabState {
  const sourceTabs = state.sourceTabs.includes(path) ? state.sourceTabs : [...state.sourceTabs, path]
  return { sourcePath: path, activePath: path, sourceTabs }
}

export function selectSourceTab(state: SourceTabState, path: string): SourceTabState {
  return openSourceTab(state, path)
}

export function closeSourceTab(state: SourceTabState, path: string): SourceTabState {
  if (state.sourceTabs.length <= 1) return state
  const sourceTabs = state.sourceTabs.filter((item) => item !== path)
  if (!sourceTabs.length) return state
  if (state.sourcePath !== path) return { ...state, sourceTabs }
  const nextPath = sourceTabs[sourceTabs.length - 1]
  return { sourcePath: nextPath, activePath: nextPath, sourceTabs }
}

export function sourceTabItems({
  files,
  sourceTabs,
  activePath,
  dirtyPaths,
}: {
  files: SourceTabFile[]
  sourceTabs: string[]
  activePath: string
  dirtyPaths: Set<string>
}): SourceTabItem[] {
  const fileByPath = new Map(files.filter(isSourceEditorFile).map((file) => [file.path, file]))
  return sourceTabs
    .map((path) => fileByPath.get(path))
    .filter((file): file is SourceTabFile => Boolean(file))
    .map((file) => ({
      path: file.path,
      name: fileName(file.path),
      kind: file.kind,
      active: file.path === activePath,
      dirty: dirtyPaths.has(file.path),
      readOnly: file.readOnly ?? false,
      canClose: sourceTabs.length > 1 && file.path !== activePath,
    }))
}

export default function App() {
  const [theme, setTheme] = useState<"dark" | "light">(() => {
    const saved = localStorage.getItem("glade-playground-theme")
    return saved === "light" ? "light" : "dark"
  })
  const [meta, setMeta] = useState<WorkspaceMetadata | null>(null)
  const [surface, setSurface] = useState<PlaygroundSurface>(() => currentPlaygroundURL().surface)
  const [versions, setVersions] = useState<Record<string, number>>({})
  const [contentByPath, setContentByPath] = useState<Record<string, string>>({})
  const [sourcePath, setSourcePath] = useState<string>("")
  const [sourceTabs, setSourceTabs] = useState<string[]>([])
  const [activePath, setActivePath] = useState<string>("")
  const [anonymousPath, setAnonymousPath] = useState<string>("anonymous.apex")
  const [anonymous, setAnonymous] = useState("")
  const [mode, setMode] = useState<"scratch" | "persist">("scratch")
  const [limitMode, setLimitMode] = useState("permissive")
  const [status, setStatus] = useState("Loading")
  const [cacheState, setCacheState] = useState<"stale" | "fresh" | "hit">("stale")
  const [result, setResult] = useState<RunResult | null>(null)
  const [problemMessage, setProblemMessage] = useState("")
  const [running, setRunning] = useState(false)
  const [dirtyPaths, setDirtyPaths] = useState<Set<string>>(new Set())
  const [advanced, setAdvanced] = useState(() => localStorage.getItem("glade-playground-advanced") === "true")
  const [commandOpen, setCommandOpen] = useState(false)
  const [resultTab, setResultTab] = useState("logs")
  const [examples, setExamples] = useState<ExampleProject[]>([])
  const [selectedExample, setSelectedExample] = useState("")
  const [canLoadExamples, setCanLoadExamples] = useState(true)
  const [examplesProblem, setExamplesProblem] = useState("")
  const [linkProblem, setLinkProblem] = useState("")
  const [loadingExampleId, setLoadingExampleId] = useState("")
  const [resetting, setResetting] = useState(false)
  const [shareNotice, setShareNotice] = useState("")
  const [runtimeState, setRuntimeState] = useState<"checking" | "ready" | "unavailable">("checking")
  const [startupAttempt, setStartupAttempt] = useState(0)
  const [classSearch, setClassSearch] = useState("")
  const [openFolders, setOpenFolders] = useState<Set<string>>(new Set())
  const [database, setDatabase] = useState<DatabaseSnapshot>({ objects: [] })
  const [selectedDatabaseObject, setSelectedDatabaseObject] = useState("")
  const [databaseSearch, setDatabaseSearch] = useState("")
  const [databaseKind, setDatabaseKind] = useState<DatabaseObjectKind>("all")

  const metaRef = useRef<WorkspaceMetadata | null>(null)
  const versionsRef = useRef<Record<string, number>>({})
  const contentRef = useRef<Record<string, string>>({})
  const sourcePathRef = useRef("")
  const sourceTabsRef = useRef<string[]>([])
  const anonymousPathRef = useRef("anonymous.apex")
  const anonymousRef = useRef("")
  const modeRef = useRef<"scratch" | "persist">("scratch")
  const limitModeRef = useRef("permissive")
  const dirtyRef = useRef<Set<string>>(new Set())
  const advancedRef = useRef(advanced)
  const canLoadExamplesRef = useRef(canLoadExamples)
  const editSeqRef = useRef(0)
  const runSeqRef = useRef(0)
  // The revision of the database that the user has looked at. The page loads
  // the database after every run, so a loaded one was not necessarily shown.
  const seenDatabaseRef = useRef<number | undefined>(undefined)

  const refreshDatabase = useCallback(async () => {
    const snapshot = await api<DatabaseSnapshot>("database")
    setDatabase(snapshot)
    setSelectedDatabaseObject((current) => {
      if (current && snapshot.objects.some((object) => object.name === current)) return current
      return snapshot.objects.find((object) => object.recordCount > 0)?.name ?? snapshot.objects[0]?.name ?? ""
    })
  }, [])

  useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark")
    localStorage.setItem("glade-playground-theme", theme)
  }, [theme])

  useEffect(() => {
    if (databaseIsShown({ surface, advanced, resultTab })) seenDatabaseRef.current = database.revision
  }, [advanced, database, resultTab, surface])

  useEffect(() => {
    metaRef.current = meta
  }, [meta])

  useEffect(() => {
    versionsRef.current = versions
  }, [versions])

  useEffect(() => {
    contentRef.current = contentByPath
  }, [contentByPath])

  useEffect(() => {
    sourcePathRef.current = sourcePath
  }, [sourcePath])

  useEffect(() => {
    sourceTabsRef.current = sourceTabs
  }, [sourceTabs])

  useEffect(() => {
    anonymousPathRef.current = anonymousPath
  }, [anonymousPath])

  useEffect(() => {
    anonymousRef.current = anonymous
  }, [anonymous])

  useEffect(() => {
    modeRef.current = mode
  }, [mode])

  useEffect(() => {
    limitModeRef.current = limitMode
  }, [limitMode])

  useEffect(() => {
    canLoadExamplesRef.current = canLoadExamples
  }, [canLoadExamples])

  useEffect(() => {
    advancedRef.current = advanced
    localStorage.setItem("glade-playground-advanced", advanced ? "true" : "false")
    if (!advanced) {
      setCommandOpen(false)
      setResultTab((current) => (current === "trace" || current === "database" ? "logs" : current))
      const nextLimitMode = metaRef.current?.policy?.limitMode || "permissive"
      limitModeRef.current = nextLimitMode
      setLimitMode(nextLimitMode)
    }
  }, [advanced])

  const replaceDirty = useCallback((next: Set<string>) => {
    dirtyRef.current = next
    setDirtyPaths(new Set(next))
  }, [])

  const markDirty = useCallback(
    (path: string) => {
      editSeqRef.current += 1
      const next = new Set(dirtyRef.current)
      next.add(path)
      replaceDirty(next)
      setCacheState("stale")
    },
    [replaceDirty],
  )

  const saveFile = useCallback(
    async (path: string, content: string) => {
      const response = await api<FileSaveResponse>("files", {
        method: "PUT",
        body: JSON.stringify({
          path,
          content,
          version: versionsRef.current[path] ?? 0,
        }),
      })
      const currentContent =
        path === anonymousPathRef.current ? anonymousRef.current : contentRef.current[path] ?? content
      const saved = applySavedContent({
        path,
        savedContent: content,
        currentContent,
        dirtyPaths: dirtyRef.current,
      })
      const nextVersions = { ...versionsRef.current, [response.file.path]: response.file.version }
      versionsRef.current = nextVersions
      setVersions(nextVersions)
      if (saved.shouldReplaceEditorContent) {
        contentRef.current = { ...contentRef.current, [path]: content }
        setContentByPath((current) => ({ ...current, [path]: content }))
      }
      setMeta((current) => {
        if (!current) return current
        const index = current.files.findIndex((file) => file.path === response.file.path)
        const files = [...current.files]
        if (index >= 0) files[index] = response.file
        else files.push(response.file)
        files.sort((a, b) => a.path.localeCompare(b.path))
        return { ...current, files, workspaceHash: response.workspaceHash }
      })
      replaceDirty(saved.dirtyPaths)
      return response
    },
    [replaceDirty],
  )

  const saveDirty = useCallback(async () => {
    setStatus("Saving")
    const dirty = new Set(dirtyRef.current)
    const source = sourcePathRef.current
    const anon = anonymousPathRef.current
    if (source && dirty.has(source)) {
      await saveFile(source, contentRef.current[source] ?? "")
    }
    if (anon && dirty.has(anon)) {
      await saveFile(anon, anonymousRef.current)
    }
    setStatus("Saved")
  }, [saveFile])

  const run = useCallback(
    async () => {
      const runSeq = runSeqRef.current + 1
      runSeqRef.current = runSeq
      const startedAtEditSeq = editSeqRef.current
      setStatus("Running")
      setProblemMessage("")
      setResult(null)
      setRunning(true)
      try {
        const dirty = new Set(dirtyRef.current)
        for (const path of pathsToSaveBeforeRun({ dirtyPaths: dirty, sourcePath: sourcePathRef.current })) {
          await saveFile(path, contentRef.current[path] ?? "")
        }
        if (!shouldApplyRunResult({ startedAtEditSeq, currentEditSeq: editSeqRef.current })) {
          setStatus("Ready")
          return
        }
        const next = await api<RunResult>("run", {
          method: "POST",
          body: JSON.stringify({
            anonymousBody: anonymousRef.current,
            mode: modeRef.current,
            limitMode: limitModeRef.current,
            useCache: true,
          }),
        })
        if (
          runSeq !== runSeqRef.current ||
          !shouldApplyRunResult({ startedAtEditSeq, currentEditSeq: editSeqRef.current })
        ) {
          return
        }
        setResult(next)
        setResultTab(resultDefaultTab(next))
        setStatus(next.status === "pass" ? "Pass" : "Error")
        setCacheState(next.cacheHit ? "hit" : "fresh")
        void refreshDatabase().catch(() => undefined)
      } catch (error) {
        if (runSeq === runSeqRef.current) {
          setProblemMessage(friendlyErrorMessage(error))
          setResultTab("problems")
          setStatus("Error")
        }
      } finally {
        if (runSeq === runSeqRef.current) {
          setRunning(false)
        }
      }
    },
    [refreshDatabase, saveFile],
  )

  const openFile = useCallback(async (path: string) => {
    const metadata = metaRef.current
    const file = metadata?.files.find((item) => item.path === path)
    if (!file) return
    setActivePath(path)
    if (file.kind === "anonymous") {
      setAnonymousPath(path)
      anonymousPathRef.current = path
      const cached = contentRef.current[path]
      const content = cached ?? (await readWorkspaceFile(path))
      anonymousRef.current = content
      setAnonymous(content)
      setContentByPath((current) => ({ ...current, [path]: content }))
      return
    }
    const cached = contentRef.current[path]
    const content = cached ?? (await readWorkspaceFile(path))
    sourcePathRef.current = path
    setSourcePath(path)
    if (isSourceEditorFile(file)) {
      const next = openSourceTab({ sourcePath: path, activePath: path, sourceTabs: sourceTabsRef.current }, path)
      sourceTabsRef.current = next.sourceTabs
      setSourceTabs(next.sourceTabs)
    }
    setContentByPath((current) => ({ ...current, [path]: content }))
  }, [])

  const applyWorkspace = useCallback(
    async (workspace: WorkspaceMetadata, options: { preferred?: string; loadLatest?: boolean } = {}) => {
      const nextVersions = Object.fromEntries(workspace.files.map((file) => [file.path, file.version]))
      const anonymousFile = workspace.files.find((file) => file.kind === "anonymous")
      const firstSource =
        workspace.files.find((file) => file.path === options.preferred) ??
        workspace.files.find((file) => file.kind === "class") ??
        workspace.files.find(isSourceEditorFile)
      const nextContent: Record<string, string> = {}
      if (anonymousFile) nextContent[anonymousFile.path] = workspace.anonymousBody ?? ""
      const nextLimitMode = workspace.policy?.limitMode || workspace.limitMode || "permissive"
      setMeta(workspace)
      setVersions(nextVersions)
      setLimitMode(nextLimitMode)
      if (workspace.policy?.public) {
        modeRef.current = "scratch"
        setMode("scratch")
      }
      setOpenFolders(defaultOpenFolderPaths(workspace.files))
      setAnonymousPath(anonymousFile?.path ?? "anonymous.apex")
      setAnonymous(workspace.anonymousBody ?? "")
      setContentByPath(nextContent)
      setSelectedExample(workspace.exampleId ?? "")
      replaceDirty(new Set())
      metaRef.current = workspace
      contentRef.current = nextContent
      versionsRef.current = nextVersions
      limitModeRef.current = nextLimitMode
      anonymousPathRef.current = anonymousFile?.path ?? "anonymous.apex"
      anonymousRef.current = workspace.anonymousBody ?? ""
      sourcePathRef.current = ""
      sourceTabsRef.current = []
      setSourcePath("")
      setSourceTabs([])
      setActivePath("")
      if (firstSource) {
        await openFile(firstSource.path)
      }
      if (options.loadLatest ?? true) {
        const latest = await api<{ found: boolean; result?: RunResult }>("runs/latest").catch(() => null)
        if (latest?.found && latest.result) {
          setResult(latest.result)
          setCacheState(latest.result.cacheHit ? "hit" : "fresh")
        }
      }
      void refreshDatabase().catch(() => undefined)
      setStatus("Ready")
    },
    [openFile, refreshDatabase, replaceDirty],
  )

  const loadWorkspace = useCallback(
    async (preferred?: string) => {
      setStatus("Loading")
      const workspace = await api<WorkspaceMetadata>("workspace")
      await applyWorkspace(workspace, { preferred, loadLatest: true })
    },
    [applyWorkspace],
  )

  const groups = useMemo(() => {
    const files = meta?.files ?? []
    return workspaceSidebarGroups(files, classSearch).filter((group) => group.files.length > 0 || group.forceVisible)
  }, [classSearch, meta?.files])

  const activeSourceFile = useMemo(() => meta?.files.find((file) => file.path === sourcePath), [meta?.files, sourcePath])
  const sourceTabList = useMemo(
    () =>
      sourceTabItems({
        files: meta?.files ?? [],
        sourceTabs,
        activePath: sourcePath,
        dirtyPaths,
      }),
    [dirtyPaths, meta?.files, sourcePath, sourceTabs],
  )
  const sourceReadOnly = activeSourceFile?.readOnly ?? false
  const sourceContent = sourcePath ? contentByPath[sourcePath] ?? "" : ""
  const runTime = result ? `${(result.compileMs ?? 0) + (result.executeMs ?? 0)} ms` : "-"
  const logs = result?.logs ?? []
  const diagnostics = result?.diagnostics ?? []
  const vars = result?.vars ?? []
  const limits = result?.limits ?? {}
  const orgDiff = result?.orgDiff ?? []
  const showExampleFirst = examples.length > 0 && canLoadExamples
  const showWorkspaceTree = advanced || !showExampleFirst
  const visibleDatabaseObjects = useMemo(() => {
    const needle = databaseSearch.trim().toLowerCase()
    const kindFiltered =
      databaseKind === "all" ? database.objects : database.objects.filter((object) => object.kind === databaseKind)
    if (!needle) return kindFiltered
    return kindFiltered.filter((object) => {
      return object.name.toLowerCase().includes(needle) || (object.label ?? "").toLowerCase().includes(needle)
    })
  }, [database.objects, databaseKind, databaseSearch])
  const activeDatabaseObject = useMemo(() => {
    return visibleDatabaseObjects.find((object) => object.name === selectedDatabaseObject) ?? visibleDatabaseObjects[0]
  }, [selectedDatabaseObject, visibleDatabaseObjects])
  const databaseKindCounts = useMemo(() => {
    const counts: Record<DatabaseObjectKind, number> = {
      all: database.objects.length,
      standard: 0,
      custom: 0,
      system: 0,
      custom_metadata: 0,
      custom_setting: 0,
    }
    for (const object of database.objects) {
      counts[object.kind] = (counts[object.kind] ?? 0) + 1
    }
    return counts
  }, [database.objects])
  const cacheLabel = cacheState === "hit" ? "cache hit" : cacheState === "fresh" ? "cache fresh" : "cache stale"
  const dbPath = meta?.dbPath?.trim() ?? ""
  const dbStateLabel = dbPath || "memory-only"
  const policy = meta?.policy
  const publicPolicy = policy?.public ?? false
  const timeoutLabel = policy?.runTimeoutMs ? formatTimeout(policy.runTimeoutMs) : ""
  const limitCaps = policy?.limitCaps ?? {}
  const workspaceLimit = policy?.maxWorkspaceFiles
    ? `${policy.maxWorkspaceFiles} files${policy.maxWorkspaceBytes ? ` / ${formatBytes(policy.maxWorkspaceBytes)}` : ""}`
    : ""
  const onSourceChange = (value: string) => {
    if (!sourcePath || sourceReadOnly) return
    contentRef.current = { ...contentRef.current, [sourcePath]: value }
    setContentByPath((current) => ({ ...current, [sourcePath]: value }))
    markDirty(sourcePath)
  }

  const onAnonymousChange = (value: string) => {
    anonymousRef.current = value
    setAnonymous(value)
    markDirty(anonymousPath)
  }

  const createClass = async () => {
    const suffix = Date.now().toString().slice(-4)
    const name = `Scratch${suffix}`
    const path = `force-app/main/default/classes/${name}.cls`
    const content = `public class ${name} {\n  public static String label() {\n    return '${name}';\n  }\n}\n`
    setStatus("Saving")
    await saveFile(path, content)
    sourcePathRef.current = path
    setSourcePath(path)
    setActivePath(path)
    const next = openSourceTab({ sourcePath: path, activePath: path, sourceTabs: sourceTabsRef.current }, path)
    sourceTabsRef.current = next.sourceTabs
    setSourceTabs(next.sourceTabs)
    setStatus("Saved")
  }

  const loadExampleById = useCallback(
    async (
      id: string,
      options: {
        confirmDirty?: boolean
        updateUrl?: boolean
        preferred?: string
        clearLinkProblem?: boolean
        // The page loads the example by itself as it opens. The user did not ask to delete anything.
        automatic?: boolean
      } = {},
    ) => {
      if (!id || !canLoadExamplesRef.current) return false
      const shouldConfirm = options.confirmDirty ?? true
      if (shouldConfirm && dirtyRef.current.size > 0 && !window.confirm("Load example and replace this scratch workspace?")) return false
      runSeqRef.current += 1
      setRunning(false)
      setStatus("Loading")
      setProblemMessage("")
      setResult(null)
      setResultTab("logs")
      setCacheState("stale")
      setLoadingExampleId(id)
      try {
        const workspace = await api<WorkspaceMetadata>("examples/load", {
          method: "POST",
          body: JSON.stringify({ id, seenDatabase: seenDatabaseRef.current, automatic: options.automatic }),
        })
        await applyWorkspace(workspace, { preferred: options.preferred, loadLatest: false })
        setSelectedExample(id)
        if (options.clearLinkProblem ?? true) setLinkProblem("")
        if (options.updateUrl ?? true) {
          replacePlaygroundURL({ surface: "apex", example: id })
        }
        void refreshDatabase().catch(() => undefined)
        return true
      } finally {
        setLoadingExampleId("")
      }
    },
    [applyWorkspace, refreshDatabase],
  )

  const loadExample = useCallback(async () => {
    await loadExampleById(selectedExample)
  }, [loadExampleById, selectedExample])

  const runExampleById = useCallback(
    async (id: string) => {
      if (await loadExampleById(id)) {
        await run()
      }
    },
    [loadExampleById, run],
  )

  useEffect(() => {
    let cancelled = false
    void (async () => {
      setStatus("Loading")
      setProblemMessage("")
      setExamplesProblem("")
      setRuntimeState("checking")
      await requireReady()
      if (cancelled) return
      setRuntimeState("ready")
      const linkedState = currentPlaygroundURL()
      let nextExamples: ExampleProject[] = []
      let nextCanLoad = false
      let unseenRecords = ""
      try {
        const body = await api<{ examples: ExampleProject[]; canLoad: boolean }>("examples")
        if (cancelled) return
        nextExamples = body.examples ?? []
        nextCanLoad = body.canLoad
        setExamples(nextExamples)
        canLoadExamplesRef.current = nextCanLoad
        setCanLoadExamples(nextCanLoad)
        const linked = linkedState.example ?? ""
        const resolved = resolveInitialExample(
          linked,
          nextExamples.map((example) => example.id),
        )
        setLinkProblem(resolved.problem)
        const initial = resolved.initial
        setSelectedExample(initial)
        if (linkedState.surface === "apex" && nextCanLoad && initial) {
          await loadExampleById(initial, {
            confirmDirty: false,
            updateUrl: false,
            preferred: linkedState.file,
            clearLinkProblem: resolved.clearProblemOnLoad,
            automatic: true,
          })
          return
        }
      } catch (error) {
        if (!cancelled && isConflict(error)) {
          unseenRecords = friendlyErrorMessage(error)
        } else if (!cancelled) {
          setCanLoadExamples(false)
          setExamplesProblem(friendlyErrorMessage(error))
        }
      }
      if (cancelled) return
      await loadWorkspace(linkedState.surface === "apex" ? linkedState.file : undefined)
      if (!cancelled && unseenRecords) {
        setProblemMessage(unseenRecords)
        setResultTab("problems")
        setStatus("Error")
      }
    })().catch((error) => {
      if (cancelled) return
      setRuntimeState("unavailable")
      setProblemMessage(friendlyErrorMessage(error))
      setResultTab("problems")
      setStatus("Error")
    })
    return () => {
      cancelled = true
    }
  }, [loadExampleById, loadWorkspace, startupAttempt])

  const deleteWorkspaceFile = async (path: string) => {
    if (!window.confirm(`Delete ${fileName(path)} from this workspace?`)) return
    runSeqRef.current += 1
    setRunning(false)
    setStatus("Deleting")
    setProblemMessage("")
    setResult(null)
    await api(`files?path=${encodeURIComponent(path)}`, { method: "DELETE" })
    const workspace = await api<WorkspaceMetadata>("workspace")
    const preferred = sourcePathRef.current === path ? undefined : sourcePathRef.current
    setCacheState("stale")
    await applyWorkspace(workspace, { preferred, loadLatest: false })
  }

  const resetPlayground = useCallback(async () => {
    if (resetting) return
    if (
      selectedExample &&
      dirtyRef.current.size > 0 &&
      !window.confirm("Restore this example and discard your edits?")
    ) {
      return
    }
    setResetting(true)
    setStatus("Resetting")
    setProblemMessage("")
    try {
      if (selectedExample && canLoadExamplesRef.current) {
        await loadExampleById(selectedExample, { confirmDirty: false, updateUrl: false })
      } else {
        await api("reset", { method: "POST", body: JSON.stringify({ seenDatabase: seenDatabaseRef.current }) })
        await refreshDatabase()
        setResult(null)
        setResultTab("logs")
      }
      setCacheState("stale")
      setStatus(selectedExample ? "Restored" : "Ready")
    } catch (error) {
      // Have the records ready that the message is about.
      if (isConflict(error)) void refreshDatabase().catch(() => undefined)
      setProblemMessage(friendlyErrorMessage(error))
      setResultTab("problems")
      setStatus("Error")
    } finally {
      setResetting(false)
    }
  }, [loadExampleById, refreshDatabase, resetting, selectedExample])

  const seedOrg = async () => {
    setStatus("Seeding")
    await api("seed", { method: "POST" })
    await refreshDatabase()
    setCacheState("stale")
    setStatus("Seeded")
  }

  const changeSurface = (value: string) => {
    const next = value as PlaygroundSurface
    setSurface(next)
    setShareNotice("")
    replacePlaygroundURL({
      surface: next,
      ...(next === "apex" && selectedExample ? { example: selectedExample } : {}),
    })
  }

  const copyShareLink = async () => {
    if (typeof window === "undefined") return
    const shareState = {
      surface,
      ...(surface === "apex" && selectedExample ? { example: selectedExample } : {}),
      ...(surface === "apex" && sourcePath ? { file: sourcePath } : {}),
    }
    const url = canonicalPlaygroundURL(window.location.href, shareState)
    replacePlaygroundURL(shareState)
    try {
      await navigator.clipboard.writeText(url.toString())
      setShareNotice("Link copied")
    } catch {
      setShareNotice("Copy unavailable — use the address bar")
    }
  }

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const key = event.key.toLowerCase()
      if ((event.metaKey || event.ctrlKey) && key === "enter" && surface === "apex") {
        event.preventDefault()
        void run()
      }
      if ((event.metaKey || event.ctrlKey) && key === "s" && surface === "apex") {
        event.preventDefault()
        void saveDirty().catch((error) => {
          setProblemMessage(friendlyErrorMessage(error))
          setResultTab("problems")
          setStatus("Error")
        })
      }
      if ((event.metaKey || event.ctrlKey) && event.shiftKey && key === "r" && surface === "apex") {
        event.preventDefault()
        void resetPlayground()
      }
      if (advancedRef.current && (event.metaKey || event.ctrlKey) && key === "k") {
        event.preventDefault()
        setCommandOpen(true)
      }
      if (event.key === "Escape") setCommandOpen(false)
    }
    document.addEventListener("keydown", onKeyDown)
    return () => document.removeEventListener("keydown", onKeyDown)
  }, [resetPlayground, run, saveDirty, surface])

  const saveAndHandle = () => {
    void saveDirty().catch((error) => {
      setProblemMessage(friendlyErrorMessage(error))
      setResultTab("problems")
      setStatus("Error")
    })
  }

  const runAndHandle = () => {
    void run().catch((error) => {
      setProblemMessage(friendlyErrorMessage(error))
      setResultTab("problems")
      setStatus("Error")
    })
  }

  const loadExampleAndHandle = () => {
    void loadExample().catch((error) => {
      setProblemMessage(friendlyErrorMessage(error))
      setResultTab("problems")
      setStatus("Error")
    })
  }

  const createClassAndHandle = () => {
    void createClass().catch((error) => {
      setProblemMessage(friendlyErrorMessage(error))
      setResultTab("problems")
      setStatus("Error")
    })
  }

  const seedOrgAndHandle = () => {
    void seedOrg().catch((error) => {
      setProblemMessage(friendlyErrorMessage(error))
      setResultTab("problems")
      setStatus("Error")
    })
  }

  const toggleFolder = (path: string) => {
    setOpenFolders((current) => {
      const next = new Set(current)
      if (next.has(path)) next.delete(path)
      else next.add(path)
      return next
    })
  }

  const closeSourceTabAndHandle = (path: string) => {
    const next = closeSourceTab({ sourcePath, activePath, sourceTabs }, path)
    sourceTabsRef.current = next.sourceTabs
    setSourceTabs(next.sourceTabs)
    if (next.sourcePath !== sourcePath) {
      void openFile(next.sourcePath).catch((error) => {
        setProblemMessage(friendlyErrorMessage(error))
        setStatus("Error")
      })
    }
  }

  const sourceEditor = (
    <div className="source-editor-stack min-h-0">
      <div className="source-tab-strip" data-testid="source-tab-strip" aria-label="Open source files">
        {sourceTabList.length ? (
          sourceTabList.map((tab) => {
            const TabIcon = tab.kind === "trigger" ? Zap : FileCode2
            return (
              <div
                key={tab.path}
                className={cn("source-tab", tab.active && "active", tab.readOnly && "read-only")}
                data-dirty={tab.dirty ? "true" : "false"}
              >
                <button
                  className="source-tab-main"
                  onClick={() => {
                    const next = selectSourceTab({ sourcePath, activePath, sourceTabs }, tab.path)
                    sourceTabsRef.current = next.sourceTabs
                    setSourceTabs(next.sourceTabs)
                    void openFile(tab.path).catch((error) => {
                      setProblemMessage(friendlyErrorMessage(error))
                      setStatus("Error")
                    })
                  }}
                  title={tab.path}
                >
                  <TabIcon className={cn("source-tab-icon", tab.kind === "trigger" && "trigger")} />
                  <span>{tab.name}</span>
                  {tab.dirty ? <span className="source-tab-dirty" aria-label={`${tab.name} has unsaved changes`} /> : null}
                </button>
                {tab.canClose ? (
                  <Button
                    variant="ghost"
                    size="icon"
                    className="source-tab-close"
                    onClick={() => closeSourceTabAndHandle(tab.path)}
                    title={`Close ${tab.name}`}
                  >
                    <Trash2 />
                  </Button>
                ) : null}
              </div>
            )
          })
        ) : (
          <div className="source-tab-empty">
            <FileCode2 className="size-3.5" />
            Choose a file from the workspace
          </div>
        )}
      </div>
      <CodeEditor
        title="Apex Source"
        contextLabel={sourcePath ? fileName(sourcePath) : "No source"}
        contextTitle={sourcePath || "No source file selected"}
        value={sourceContent}
        onChange={onSourceChange}
        readOnly={sourceReadOnly}
        className="min-h-0 flex-1"
      />
    </div>
  )

  const databaseBrowser = (
    <div className="database-browser">
      <div className="database-sidebar">
        <div className="database-filter-strip">
          {databaseKindFilters.map((filter) => (
            <button
              key={filter.value}
              className={cn("database-filter", databaseKind === filter.value && "selected")}
              onClick={() => setDatabaseKind(filter.value)}
            >
              <span>{filter.label}</span>
              <strong>{databaseKindCounts[filter.value] ?? 0}</strong>
            </button>
          ))}
        </div>
        <label className="database-search">
          <Search className="size-3.5 shrink-0" />
          <input
            value={databaseSearch}
            onChange={(event) => setDatabaseSearch(event.target.value)}
            placeholder="Find object"
          />
        </label>
        <ScrollArea className="min-h-0 flex-1">
          <div className="space-y-1 p-2">
            {visibleDatabaseObjects.length ? (
              visibleDatabaseObjects.map((object) => (
                <button
                  key={object.name}
                  className={cn("database-object", activeDatabaseObject?.name === object.name && "selected")}
                  onClick={() => setSelectedDatabaseObject(object.name)}
                  title={object.name}
                >
                  <Database className="size-3.5 shrink-0 text-primary" />
                  <span className="min-w-0 flex-1 truncate">{object.name}</span>
                  <span className="font-mono text-[10px] text-muted-foreground">{object.recordCount}</span>
                </button>
              ))
            ) : (
              <EmptyState
                title={database.objects.length ? "No matching objects" : "No objects yet"}
                description={
                  database.objects.length
                    ? "Clear the object filters to see the full local schema."
                    : "Run DML or seed local data, then return here to inspect records."
                }
                action={
                  database.objects.length
                    ? {
                        label: "Clear filters",
                        onClick: () => {
                          setDatabaseKind("all")
                          setDatabaseSearch("")
                        },
                      }
                    : undefined
                }
              />
            )}
          </div>
        </ScrollArea>
      </div>
      <div className="database-table-wrap">
        <div className="database-table-header">
          <div className="min-w-0">
            <div className="truncate text-xs font-semibold">{activeDatabaseObject?.name ?? "No object"}</div>
            <div className="truncate text-[11px] text-muted-foreground">
              {activeDatabaseObject
                ? `${activeDatabaseObject.recordCount} rows${activeDatabaseObject.label ? ` · ${activeDatabaseObject.label}` : ""}`
                : "Run code or seed data to inspect records"}
            </div>
          </div>
        </div>
        <ScrollArea className="min-h-0 flex-1">
          {activeDatabaseObject?.rows.length ? (
            <table className="database-table">
              <thead>
                <tr>
                  {activeDatabaseObject.columns.map((column) => (
                    <th key={column}>{column}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {activeDatabaseObject.rows.map((row) => (
                  <tr key={row.id}>
                    {activeDatabaseObject.columns.map((column) => (
                      <td key={column}>{valuePreview(row.fields[column])}</td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <EmptyState
              title={activeDatabaseObject ? "No rows yet" : "Choose an object"}
              description={
                activeDatabaseObject
                  ? "Run code that inserts records, or seed local data when that control is available."
                  : "Select an object on the left to inspect its local records."
              }
            />
          )}
        </ScrollArea>
      </div>
    </div>
  )

  const renderSourceTree = (nodes: WorkspaceTreeNode<WorkspaceFile>[], level = 0) =>
    nodes.map((node) => {
      if (node.kind === "folder") {
        const open = classSearch.trim() !== "" || openFolders.has(node.path)
        return (
          <div key={node.id}>
            <button
              className="tree-row"
              style={{ paddingLeft: `${8 + level * 13}px` }}
              onClick={() => toggleFolder(node.path)}
              title={node.path}
            >
              <ChevronRight className={cn("tree-chevron", open && "open")} />
              {open ? <FolderOpen className="tree-icon text-primary" /> : <Folder className="tree-icon" />}
              <span className="tree-name">{node.name}</span>
            </button>
            {open ? <div>{renderSourceTree(node.children, level + 1)}</div> : null}
          </div>
        )
      }
      const file = node.file
      if (!file) return null
      const selected = file.path === activePath || file.path === sourcePath
      const dirty = dirtyPaths.has(file.path)
      const FileIcon = sourceFileIconName(file) === "trigger" ? Zap : FileCode2
      return (
        <div
          key={node.id}
          className={cn("tree-row tree-file-row file-row", selected && "selected")}
          style={{ paddingLeft: `${22 + level * 13}px` }}
        >
          <FileIcon className={cn("tree-icon", file.kind === "trigger" ? "text-amber-500" : "text-primary")} />
          <button
            className="min-w-0 flex-1 border-0 bg-transparent p-0 text-left text-inherit"
            onClick={() => {
              void openFile(file.path).catch((error) => {
                setProblemMessage(friendlyErrorMessage(error))
                setStatus("Error")
              })
            }}
            title={file.path}
          >
            <span className="tree-name text-xs font-medium">{fileName(file.path)}</span>
          </button>
          <span className="flex shrink-0 items-center gap-1 font-mono text-[10px] text-muted-foreground">
            {dirty ? <CircleDashed className="size-3 text-amber-500" /> : null}
          </span>
          {advanced && !file.readOnly && (file.kind === "class" || file.kind === "trigger") ? (
            <Button
              variant="ghost"
              size="icon"
              className="size-7 shrink-0 text-muted-foreground hover:text-destructive"
              title={`Delete ${fileName(file.path)}`}
              onClick={() => {
                void deleteWorkspaceFile(file.path).catch((error) => {
                  setProblemMessage(friendlyErrorMessage(error))
                  setStatus("Error")
                })
              }}
            >
              <Trash2 />
            </Button>
          ) : null}
        </div>
      )
    })

  return (
    <div className="playground-shell flex h-screen min-h-[720px] flex-col bg-background text-foreground">
      <header className="topbar flex h-16 shrink-0 items-center justify-between px-4">
        <div className="flex min-w-0 items-center gap-3">
          <div className="brand-mark text-sm">G</div>
          <div className="min-w-0">
            <h1 className="truncate text-sm font-semibold">Glade Playground</h1>
            <div className="flex items-center gap-2 text-[11px] text-muted-foreground">
              <span>Apex, Visualforce, and LWC</span>
              <span className="text-muted-foreground/50">/</span>
              <span>{meta?.id ?? "default"}</span>
              <span className="workspace-hash font-mono">{shortHash(meta?.workspaceHash)}</span>
            </div>
          </div>
          <div className="status-badges flex items-center gap-2">
            <Badge variant={statusVariant(status)}>{status}</Badge>
            {surface === "apex" ? <Badge variant={cacheState === "stale" ? "warning" : "success"}>{cacheLabel}</Badge> : null}
            <Badge variant={runtimeState === "ready" ? "success" : runtimeState === "unavailable" ? "danger" : "warning"}>
              runtime {runtimeState}
            </Badge>
          </div>
        </div>
        <div className="topbar-actions flex items-center gap-2">
          {surface === "apex" ? (
            <div className="run-mode-control" data-testid="run-mode-selector">
              <span>mode</span>
              {publicPolicy ? (
                <Badge variant="outline">scratch only</Badge>
              ) : (
                <Select
                  value={mode}
                  onValueChange={(value) => {
                    const next = value as "scratch" | "persist"
                    modeRef.current = next
                    setMode(next)
                    setCacheState("stale")
                  }}
                >
                  <SelectTrigger className="w-[118px]" aria-label="Run mode: scratch or persist">
                    <SelectValue placeholder={mode} />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="scratch">scratch</SelectItem>
                    <SelectItem value="persist">persist</SelectItem>
                  </SelectContent>
                </Select>
              )}
              <span className="sr-only">scratch persist</span>
            </div>
          ) : null}
          {surface === "apex" && advanced ? (
            <>
              {publicPolicy ? (
                <Badge variant="outline">strict limits</Badge>
              ) : (
                <Select
                  value={limitMode}
                  onValueChange={(value) => {
                    limitModeRef.current = value
                    setLimitMode(value)
                    setCacheState("stale")
                  }}
                >
                  <SelectTrigger className="w-[132px]" aria-label="Governor limit mode">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="permissive">permissive</SelectItem>
                    <SelectItem value="strict">strict</SelectItem>
                  </SelectContent>
                </Select>
              )}
              <Button variant="outline" size="icon" onClick={saveAndHandle} title="Save">
                <Save />
              </Button>
              <Button
                className="topbar-command font-mono text-xs"
                variant="ghost"
                onClick={() => setCommandOpen(true)}
                title="Command"
              >
                <Command />
                /
              </Button>
            </>
          ) : null}
          {surface === "apex" ? (
            <>
              <Button className="run-button" onClick={runAndHandle} disabled={running || runtimeState !== "ready"} title="Run">
                <Play />
                Run
              </Button>
              <Button variant="outline" onClick={() => void resetPlayground()} disabled={resetting} title="Restore example and reset data">
                <RotateCcw />
                {resetting ? "Resetting" : selectedExample ? "Restore" : "Reset data"}
              </Button>
              <label className="advanced-toggle flex items-center gap-2 rounded-sm border border-border px-2 py-1 text-xs text-muted-foreground">
                <Switch id="advanced-toggle" checked={advanced} onCheckedChange={setAdvanced} aria-label="Show advanced tools" />
                Advanced
              </label>
            </>
          ) : null}
          <Button variant="outline" onClick={() => void copyShareLink()} title="Copy a link to this view">
            <Copy />
            Share
          </Button>
          <Button variant="ghost" asChild>
            <a href="https://glade.sh/guide/" target="_blank" rel="noreferrer">
              Docs
            </a>
          </Button>
          <Button
            variant="ghost"
            size="icon"
            onClick={() => setTheme(theme === "dark" ? "light" : "dark")}
            title="Theme"
          >
            {theme === "dark" ? <Sun /> : <Moon />}
          </Button>
        </div>
      </header>

      <div className="experience-bar">
        <div className="surface-tabs" role="group" aria-label="Playground surfaces">
          {(["apex", "visualforce", "lwc"] as const).map((item) => (
            <button
              key={item}
              type="button"
              aria-pressed={surface === item}
              className={cn("surface-tab", surface === item && "active")}
              onClick={() => changeSurface(item)}
            >
              {item === "lwc" ? "LWC" : item.charAt(0).toUpperCase() + item.slice(1)}
            </button>
          ))}
        </div>
        {surface === "apex" ? (
          <div className="policy-summary" data-testid="playground-policy">
            <ShieldCheck />
            <span>{publicPolicy ? "Public preview" : "Local workspace"}</span>
            <span>{publicPolicy ? "scratch runs only" : `${mode} state`}</span>
            <span>{timeoutLabel ? `${timeoutLabel} timeout` : "no server timeout"}</span>
            {policy?.ratePerMinute ? <span>{policy.ratePerMinute} actions/min</span> : null}
            {workspaceLimit ? <span>{workspaceLimit} workspace</span> : null}
            {limitCaps.queries ? <span>{limitCaps.queries} SOQL queries</span> : null}
            {limitCaps.dmlStatements ? <span>{limitCaps.dmlStatements} DML statements</span> : null}
          </div>
        ) : (
          <div className="policy-summary">
            <ShieldCheck />
            <span>Local project preview</span>
            <span>not executed in this Apex workbench</span>
          </div>
        )}
        <div className="share-notice" aria-live="polite">{shareNotice}</div>
      </div>

      {surface !== "apex" ? (
        <SurfaceGuide surface={surface} />
      ) : !meta && status === "Error" ? (
        <main className="startup-state-wrap">
          <section className="pane startup-state" role="alert">
            <CircleAlert className="size-7 text-red-500" />
            <h2>Playground didn’t load</h2>
            <p>{problemMessage || "The runtime is unavailable."}</p>
            <Button onClick={() => setStartupAttempt((attempt) => attempt + 1)}>Try again</Button>
          </section>
        </main>
      ) : (
      <main className="playground-main grid min-h-0 flex-1 gap-3 overflow-hidden p-3">
        <aside className="pane flex min-h-0 min-w-0 flex-col overflow-hidden">
          <header className="pane-header">
            <div className="flex items-center gap-2">
              {showExampleFirst ? <BookOpen className="size-4 text-primary" /> : <FolderTree className="size-4 text-primary" />}
              <h2 className="text-sm font-semibold">{showExampleFirst ? "Examples" : "Workspace"}</h2>
            </div>
            {advanced ? (
              <Button size="sm" variant="outline" onClick={createClassAndHandle} title="New class">
                <Plus />
                Class
              </Button>
            ) : null}
          </header>
          {showExampleFirst ? (
            <ScrollArea className="examples-gallery min-h-0 flex-1">
              <div className="space-y-2 p-3">
                <p className="text-xs leading-5 text-muted-foreground">Choose an example once to load and run it.</p>
                {linkProblem ? <div className="inline-notice warning" role="alert">{linkProblem}</div> : null}
                {examplesProblem ? <div className="inline-notice danger" role="alert">{examplesProblem}</div> : null}
                {examples.map((example) => {
                  const selected = example.id === selectedExample
                  const loading = example.id === loadingExampleId
                  const runningSelected = selected && running
                  return (
                    <button
                      key={example.id}
                      className={cn("example-card w-full", selected && "selected")}
                      aria-pressed={selected}
                      aria-busy={loading || runningSelected}
                      disabled={Boolean(loadingExampleId) || running}
                      onClick={() => void runExampleById(example.id).catch((error) => {
                        setProblemMessage(friendlyErrorMessage(error))
                        setResultTab("problems")
                        setStatus("Error")
                      })}
                    >
                      <span className="flex items-start justify-between gap-2">
                        <span className="text-sm font-semibold text-foreground">{example.name}</span>
                        {loading ? <Badge variant="warning">loading</Badge> : runningSelected ? <Badge variant="warning">running</Badge> : selected ? <Badge variant="success">loaded</Badge> : <span className="example-open-label">run</span>}
                      </span>
                      <span className="mt-1 block text-left text-xs leading-5 text-muted-foreground">{example.description}</span>
                      <span className="mt-2 flex flex-wrap gap-1">
                        {(example.tags ?? []).map((tag) => (
                          <Badge key={tag} variant="outline">
                            {tag}
                          </Badge>
                        ))}
                      </span>
                    </button>
                  )
                })}
              </div>
            </ScrollArea>
          ) : examples.length > 0 ? (
            <div className="border-b border-border p-3 text-xs leading-5 text-muted-foreground">
              Built-in examples are listed, but this workspace cannot load them. Use Advanced to inspect files.
            </div>
          ) : examplesProblem ? (
            <div className="p-3">
              <div className="inline-notice danger" role="alert">Examples could not be loaded. {examplesProblem}</div>
            </div>
          ) : null}
          {showWorkspaceTree ? (
            <div className="flex min-h-0 flex-1 flex-col border-t border-border p-3">
              {groups.map((group) => {
                return (
                  <div key={group.label} className="flex min-h-0 flex-1 flex-col">
                    <div className="mb-2 flex items-center gap-2 text-[11px] font-semibold uppercase text-muted-foreground">
                      <FileCode2 className="size-3.5" />
                      {group.label}
                    </div>
                    <label className="workspace-tree-search mb-2 flex h-8 min-w-0 items-center gap-2 rounded-sm border border-border bg-background/70 px-2 text-muted-foreground">
                      <Search className="size-3.5 shrink-0" />
                      <input
                        className="min-w-0 flex-1 border-0 bg-transparent text-xs text-foreground outline-none placeholder:text-muted-foreground"
                        value={classSearch}
                        onChange={(event) => setClassSearch(event.target.value)}
                        placeholder="Search classes"
                      />
                    </label>
                    <div className="workspace-tree-scroll min-h-0 flex-1">
                      <div className="workspace-tree-content space-y-0.5 pr-3">
                        {group.files.length === 0 ? (
                          <div className="rounded-sm border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
                            No matching classes
                          </div>
                        ) : null}
                        {renderSourceTree(group.tree)}
                      </div>
                    </div>
                  </div>
                )
              })}
            </div>
          ) : null}
        </aside>

        <section className="min-h-0">
          <div className="editor-grid grid h-full min-h-0 gap-3">
            {sourceEditor}
            <CodeEditor
              title="Execute Anonymous"
              value={anonymous}
              onChange={onAnonymousChange}
              runLabel={running ? "Running" : "Run"}
              running={running}
              onRun={runAndHandle}
            />
          </div>
        </section>

        <aside className="pane output-pane min-h-0">
          <header className="pane-header">
            <div className="flex min-w-0 items-center gap-2">
              {status === "Pass" ? (
                <CheckCircle2 className="size-4 text-primary" />
              ) : status === "Error" ? (
                <CircleAlert className="size-4 text-red-500" />
              ) : (
                <Boxes className="size-4 text-primary" />
              )}
              <h2 className="truncate text-sm font-semibold">Output</h2>
            </div>
            <div className="flex min-w-0 items-center gap-2">
              <div className="database-state" title={dbPath || "No database path configured"}>
                <Database className="size-3.5" />
                <span>{dbStateLabel}</span>
              </div>
              {!publicPolicy ? (
                <Button variant="ghost" size="icon" onClick={seedOrgAndHandle} title="Seed data">
                  <Database />
                </Button>
              ) : null}
              <Button variant="ghost" size="icon" onClick={() => void resetPlayground()} disabled={resetting} title="Restore example and reset data">
                <RotateCcw />
              </Button>
            </div>
          </header>

          <div className="grid grid-cols-4 gap-2 p-3">
            <div className="metric">
              <span>Status</span>
              <strong>{result?.status ?? "-"}</strong>
            </div>
            <div className="metric">
              <span>Time</span>
              <strong>{runTime}</strong>
            </div>
            <div className="metric">
              <span>DML</span>
              <strong>{limits.dmlStatements ?? 0}</strong>
            </div>
            <div className="metric">
              <span>Rows</span>
              <strong>{limits.dmlRows ?? 0}</strong>
            </div>
          </div>

          <Tabs value={resultTab} onValueChange={setResultTab} className="flex min-h-0 flex-1 flex-col px-3 pb-3">
            <TabsList className={cn("grid w-full", advanced ? "grid-cols-7" : "grid-cols-5")}>
              <TabsTrigger value="logs">Logs</TabsTrigger>
              <TabsTrigger value="vars">Vars</TabsTrigger>
              <TabsTrigger value="limits">Limits</TabsTrigger>
              <TabsTrigger value="orgDiff">Org diff</TabsTrigger>
              <TabsTrigger value="problems">Problems</TabsTrigger>
              {advanced ? (
                <TabsTrigger value="database" data-testid="output-database-tab">
                  Database
                </TabsTrigger>
              ) : null}
              {advanced ? <TabsTrigger value="trace">Trace</TabsTrigger> : null}
            </TabsList>
            <TabsContent value="logs" className="min-h-0 flex-1">
              <ScrollArea className="result-box">
                {logs.length ? (
                  <pre>{logs.join("\n")}</pre>
                ) : result?.errorMessage ? (
                  <div className="problem danger m-3">{result.errorMessage}</div>
                ) : (
                  <EmptyState
                    title={result ? "Run completed without debug logs" : "Run an example to see its logs"}
                    description={result ? "Add System.debug output if you want values to appear here." : "Choose an example to load and run it, or review the current code and press Run."}
                    action={!result ? { label: "Run example", onClick: runAndHandle } : undefined}
                  />
                )}
              </ScrollArea>
            </TabsContent>
            <TabsContent value="vars" className="min-h-0 flex-1">
              <ScrollArea className="result-box">
                <table className="result-table">
                  <tbody>
                    {vars.length ? (
                      vars.map((item) => (
                        <tr key={item.name}>
                          <th>{item.name}</th>
                          <td>{item.type || "-"}</td>
                          <td>{valuePreview(item.value)}</td>
                        </tr>
                      ))
                    ) : null}
                  </tbody>
                </table>
                {!vars.length ? <EmptyState title="No captured variables" description="Run an example that leaves values in scope to inspect them here." /> : null}
              </ScrollArea>
            </TabsContent>
            <TabsContent value="problems" className="min-h-0 flex-1">
              <ScrollArea className="result-box">
                <div className="space-y-2 p-3">
                  {problemMessage ? <div className="problem danger">{problemMessage}</div> : null}
                  {diagnostics.length ? (
                    diagnostics.map((item, index) => (
                      <div className="problem" key={`${item.message}-${index}`}>
                        <Badge variant={item.severity === "error" ? "danger" : "warning"}>{item.severity}</Badge>
                        <span>{item.message}</span>
                        {item.line ? <code>{item.line}:{item.column ?? 0}</code> : null}
                      </div>
                    ))
                  ) : !problemMessage ? <EmptyState title="No problems" description="Compile, runtime, timeout, and service errors will appear here." /> : null}
                </div>
              </ScrollArea>
            </TabsContent>
            <TabsContent value="limits" className="min-h-0 flex-1">
              <ScrollArea className="result-box">
                <table className="result-table">
                  <tbody>
                    {result && Object.entries(limits).length ? (
                      Object.entries(limits).map(([key, value]) => (
                        <tr key={key}>
                          <th>{key}</th>
                          <td>{limitUsagePreview(key, value, limitCaps)}</td>
                        </tr>
                      ))
                    ) : null}
                  </tbody>
                </table>
                {!result ? (
                  <EmptyState
                    title="Governor usage appears after a run"
                    description={timeoutLabel ? `Public runs stop after ${timeoutLabel}. Usage is shown as used / maximum.` : "Run code to see the governor counters used by the local runtime."}
                  />
                ) : null}
              </ScrollArea>
            </TabsContent>
            <TabsContent value="orgDiff" className="min-h-0 flex-1">
              <ScrollArea className="result-box">
                <table className="result-table">
                  <tbody>
                    {orgDiff.length ? (
                      orgDiff.map((item) => (
                        <tr key={item.object}>
                          <th>{item.object}</th>
                          <td>{`+${item.inserted} ~${item.updated} -${item.deleted}`}</td>
                          <td>{item.insertedIds?.join(", ") || "-"}</td>
                        </tr>
                      ))
                    ) : null}
                  </tbody>
                </table>
                {!orgDiff.length ? <EmptyState title="No org changes" description="Inserts, updates, and deletes from the latest run will be summarized here." /> : null}
              </ScrollArea>
            </TabsContent>
            {advanced ? (
              <TabsContent value="database" className="min-h-0 flex-1">
                <div className="result-box overflow-hidden">{databaseBrowser}</div>
              </TabsContent>
            ) : null}
            {advanced ? (
              <TabsContent value="trace" className="min-h-0 flex-1">
                <ScrollArea className="result-box">
                  <pre>{JSON.stringify(result?.trace ?? [], null, 2)}</pre>
                </ScrollArea>
              </TabsContent>
            ) : null}
          </Tabs>
        </aside>
      </main>
      )}

      {surface === "apex" && advanced && commandOpen ? (
        <div className="command-backdrop" onMouseDown={() => setCommandOpen(false)}>
          <div className="command-panel" onMouseDown={(event) => event.stopPropagation()}>
            <div className="flex items-center gap-2 border-b border-border px-3 py-2 text-sm text-muted-foreground">
              <Search className="size-4" />
              <span className="font-mono text-primary">glade</span>
              <span className="ml-auto text-[11px]">esc</span>
            </div>
            <div className="p-2">
              {[
                { label: "Run", icon: Play, action: runAndHandle },
                { label: "Save", icon: Save, action: saveAndHandle },
                ...(canLoadExamples && selectedExample
                  ? [{ label: "Reload example", icon: BookOpen, action: loadExampleAndHandle }]
                  : []),
                { label: "New class", icon: Plus, action: createClassAndHandle },
                ...(!publicPolicy ? [{ label: "Seed data", icon: Database, action: seedOrgAndHandle }] : []),
                { label: selectedExample ? "Restore example" : "Reset org data", icon: RefreshCcw, action: () => void resetPlayground() },
                {
                  label: theme === "dark" ? "Light mode" : "Dark mode",
                  icon: Zap,
                  action: () => setTheme(theme === "dark" ? "light" : "dark"),
                },
              ].map((item) => {
                const Icon = item.icon
                return (
                  <button
                    key={item.label}
                    className="flex w-full items-center gap-2 rounded-sm px-3 py-2 text-left text-sm hover:bg-muted"
                    onClick={() => {
                      item.action()
                      setCommandOpen(false)
                    }}
                  >
                    <Icon className="size-4 text-primary" />
                    {item.label}
                  </button>
                )
              })}
            </div>
          </div>
        </div>
      ) : null}
    </div>
  )
}
