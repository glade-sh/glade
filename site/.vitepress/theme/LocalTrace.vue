<script setup lang="ts">
import { withBase } from 'vitepress'

defineProps<{ view: 'ci' }>()
</script>

<template>
  <div class="local-trace">
    <figure aria-label="Evidence from one local process" class="plate proof">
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
