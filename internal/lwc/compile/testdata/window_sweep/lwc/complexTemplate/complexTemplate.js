import { LightningElement } from 'lwc';

// G-65-66-03 (Beta complex template expressions): the ternary in
// complexTemplate.html needs bundle API 66.0 or later. The native release
// note is the Winter '26 "Use Complex Template Expressions" Beta; the
// compile acceptance at 65.0 vs 66.0 is what the sweep records.
export default class ComplexTemplate extends LightningElement {
    items = [];
}
