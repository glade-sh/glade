import { LightningElement } from 'lwc';
import api from 'experience/blockBuilderApi';

// G-65-66-03 (module availability): experience/blockBuilderApi requires
// bundle API 66.0 or later (module_availability_generated.go, the release
// availability record). The sweep rewrites this meta to every version.
export default class ModuleAvailability extends LightningElement {
    async load() { return import('experience/blockBuilderApi'); }
}
