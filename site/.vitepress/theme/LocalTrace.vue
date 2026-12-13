<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { withBase } from 'vitepress'

defineProps<{ view: 'quickstart' | 'support' | 'ci' }>()

type CopyTarget = 'assertion' | 'command'

const ready = ref(false)
const feedback = ref<{ target: CopyTarget, message: string, copied: boolean }>()
let reset: ReturnType<typeof setTimeout>
onMounted(() => { ready.value = true })
onUnmounted(() => clearTimeout(reset))

async function copy(event: MouseEvent, target: CopyTarget) {
  const code = (event.currentTarget as HTMLButtonElement).parentElement?.querySelector('code')
  if (!code) return
  let copied = false
  try {
    await navigator.clipboard.writeText(code.textContent || '')
    copied = true
  } catch {
    if (code.isConnected) window.getSelection()?.selectAllChildren(code)
  }
  if (!code.isConnected) return

  clearTimeout(reset)
  feedback.value = {
    target,
    copied,
    message: copied ? 'Copied ' + target : 'Copy unavailable. Select and copy the text.'
  }
  reset = setTimeout(() => { feedback.value = undefined }, 3000)
}
</script>

<template>
  <div class="local-trace">
    <figure
      v-if="view === 'quickstart'"
      aria-label="One changed assertion, a named local test and its result"
      class="plate annotated"
    >
      <div class="plothead"><span>CaseServiceTest.cls</span><span class="unit">Apex</span></div>
      <div class="plotbody">
        <div class="paperplot">
          <img :src="withBase('/trace/quickstart.svg')" alt="" width="370" height="368" />
          <div class="micro m1">Line 7 <b>New → Closed</b></div>
          <div class="micro m2">Local run <b>glade test</b></div>
          <div class="micro m3"><b>Expected Closed</b><b>Actual New</b></div>
        </div>
        <ol class="notes">
          <li>
            <div class="detail">
              <div class="diagram-term">Line 7</div>
              <span class="change"><del>New</del> → <strong>Closed</strong></span>
            </div>
            <div class="copy-source">
              <code>Assert.areEqual('Closed', ticket.Status);</code>
              <button
                aria-label="Copy assertion"
                class="copy-row"
                :data-copied="feedback?.target === 'assertion' && feedback.copied || undefined"
                :disabled="!ready"
                @click="copy($event, 'assertion')"
                type="button"
                title="Copy assertion"
              >
                <svg aria-hidden="true" viewBox="0 0 24 24">
                  <path v-if="feedback?.target === 'assertion' && feedback.copied" d="m5 12 4 4L19 6" />
                  <template v-else>
                    <rect height="13" rx="2" width="12" x="8" y="8"></rect>
                    <path d="M15 5V4a1 1 0 0 0-1-1H5a2 2 0 0 0-2 2v10h2"></path>
                  </template>
                </svg>
              </button>
              <span class="copy-feedback" role="status">{{ feedback?.target === 'assertion' ? feedback.message : '' }}</span>
            </div>
          </li>
          <li>
            <div class="diagram-term">Run locally</div>
            <div class="copy-source">
              <code>glade test --project . --class CaseServiceTest --method savesCaseStatus <span class="flag">--no-progress</span></code>
              <button
                aria-label="Copy command"
                class="copy-row"
                :data-copied="feedback?.target === 'command' && feedback.copied || undefined"
                :disabled="!ready"
                @click="copy($event, 'command')"
                type="button"
                title="Copy command"
              >
                <svg aria-hidden="true" viewBox="0 0 24 24">
                  <path v-if="feedback?.target === 'command' && feedback.copied" d="m5 12 4 4L19 6" />
                  <template v-else>
                    <rect height="13" rx="2" width="12" x="8" y="8"></rect>
                    <path d="M15 5V4a1 1 0 0 0-1-1H5a2 2 0 0 0-2 2v10h2"></path>
                  </template>
                </svg>
              </button>
              <span class="copy-feedback" role="status">{{ feedback?.target === 'command' ? feedback.message : '' }}</span>
            </div>
          </li>
          <li>
            <div class="failure diagram-term">1 selected, 0 passed, 1 failed</div>
            <p>
              Expected <code class="failure">Closed</code> · Actual <code>New</code> · Exit <code>100</code>
            </p>
          </li>
        </ol>
      </div>
      <figcaption>
        <div class="barrier">
          <span aria-hidden="true" class="portal"></span><strong>Salesforce validation</strong
          ><span class="gate-detail">Run the final check separately in your org.</span
          ><span class="unit statusnote">Not run</span>
        </div>
      </figcaption>
    </figure>
    <figure
      v-else-if="view === 'support'"
      aria-label="What this run checked locally and what still requires Salesforce"
      class="plate boundary"
    >
      <div class="plothead">
        <span>CaseServiceTest.<wbr />savesCaseStatus</span><span class="unit">Line 7</span>
      </div>
      <div class="zones">
        <div class="localzone">
          <div class="zonename">
            <div class="diagram-term">Glade</div>
            <span class="unit">On your machine</span>
          </div>
          <div class="map">
            <img :src="withBase('/trace/support.svg')" alt="" width="505" height="285" />
            <div class="editline">
              L7  <span class="change"><del>New</del> → <strong>Closed</strong></span>
            </div>
            <div class="localrun">glade test</div>
            <div class="maplabel bad"><span>Expected</span><b>Closed</b></div>
            <div class="maplabel got"><span>Actual</span><b>New</b></div>
          </div>
          <div class="caption">
            <div class="failure diagram-term">1 failed locally</div>
            <p>Apex, DML and SOQL against local data.</p>
          </div>
        </div>
        <div class="orgzone">
          <div class="zonename">
            <div class="diagram-term">Salesforce</div>
            <span class="unit">Hosted</span>
          </div>
          <div class="org-figure">
            <svg aria-hidden="true" viewBox="0 0 224 148" xmlns="http://www.w3.org/2000/svg">
              <path
                d="M70 110l0 0M70 104l6 6M70 98l12 12M70 92l18 18M70 86l24 24M70 80l30 30M70 74l36 36M70 68l42 42M70 62l48 48M70 56l54 54M70 50l60 60M70 44l66 66M70 38l72 72M76 38l72 72M82 38l72 72M88 38l66 66M94 38l60 60M100 38l54 54M106 38l48 48M112 38l42 42M118 38l36 36M124 38l30 30M130 38l24 24M136 38l18 18M142 38l12 12M148 38l6 6"
                fill="none"
                stroke="var(--dust)"
                stroke-width="1.6"
              ></path>
              <path
                d="M60 32V116 M164 32V116"
                fill="none"
                stroke="var(--mid)"
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="3"
              ></path>
              <path
                d="M19 74H45 M179 74H207"
                fill="none"
                stroke="var(--mid)"
                stroke-dasharray="2 5"
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="1.4"
              ></path>
              <rect
                fill="var(--sheet)"
                height="32"
                stroke="var(--mid)"
                stroke-width="2.5"
                width="32"
                x="96"
                y="58"
              ></rect>
            </svg>
          </div>
          <div class="caption">
            <div class="diagram-term">Validation not run</div>
            <p>Deployment, permissions and org tests.</p>
          </div>
        </div>
      </div>
    </figure>
    <figure v-else aria-label="Evidence from one local process" class="plate proof">
      <div class="plothead">
        <span>CaseServiceTest.<wbr />savesCaseStatus</span><span class="unit">Local job</span>
      </div>
      <div class="plotbody">
        <div class="proof-run">
          <div class="paperplot">
            <img :src="withBase('/trace/ci.svg')" alt="" width="473" height="355" />
            <span class="nodeid a">Exit 100</span><span class="nodeid b">JSON</span><span class="nodeid c">JUnit</span>
            <div class="e-edit">
              L7  <span class="change"><del>New</del> → <strong>Closed</strong></span>
            </div>
          </div>
          <div class="e-fail">
            <div class="resultline"><code>glade test</code><strong>1 selected, 0 passed, 1 failed</strong></div>
            <span>Expected Closed · Actual New</span>
          </div>
        </div>
        <ul class="signals">
          <li>
            <div>
              <div class="failure diagram-term">Test failure</div>
              <code class="failure">exit 100</code>
            </div>
            <p>Save the reports before failing the job.</p>
          </li>
          <li>
            <div>
              <div class="diagram-term">JSON</div>
              <a class="artifact" :href="withBase('/reports/glade-test.json')"
                ><code>glade-test.json</code></a
              >
            </div>
            <p><code>summary</code>: total 1, passed 0, failed 1</p>
          </li>
          <li>
            <div>
              <div class="diagram-term">JUnit</div>
              <a class="artifact" :href="withBase('/reports/glade-junit.xml')"
                ><code>glade-junit.xml</code></a
              >
            </div>
            <p>Assertion failed on line 7</p>
          </li>
        </ul>
      </div>
      <figcaption>
        <div class="barrier">
          <span aria-hidden="true" class="portal"></span><strong>Salesforce validation</strong
          ><span class="gate-detail">A separate job needs its own org result.</span
          ><span class="unit statusnote">Not run</span>
        </div>
      </figcaption>
    </figure>
  </div>
</template>
