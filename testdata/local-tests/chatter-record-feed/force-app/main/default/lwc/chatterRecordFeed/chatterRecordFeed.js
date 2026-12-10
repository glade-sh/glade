import { LightningElement, api } from 'lwc';
import listPosts from '@salesforce/apex/ChatterRecordFeedController.listPosts';
import postMessage from '@salesforce/apex/ChatterRecordFeedController.postMessage';

export default class ChatterRecordFeed extends LightningElement {
    @api recordId;
    message = '';
    posts = [];
    busy = false;
    loaded = false;
    status = '';
    error = '';

    connectedCallback() {
        this.refresh();
    }

    get postDisabled() {
        return this.busy || !this.message.trim();
    }

    get empty() {
        return this.loaded && this.posts.length === 0;
    }

    updateMessage(event) {
        this.message = event.target.value;
    }

    async refresh() {
        if (this.busy) return;

        this.busy = true;
        this.error = '';
        this.status = 'Loading feed…';
        try {
            this.posts = await listPosts({ recordId: this.recordId });
            this.loaded = true;
            this.status = 'Feed updated.';
        } catch (error) {
            this.error = error.body?.message || 'Could not load the record feed.';
            this.status = '';
        } finally {
            this.busy = false;
        }
    }

    async publish(event) {
        event.preventDefault();
        if (this.postDisabled) return;

        const form = event.currentTarget;
        this.busy = true;
        this.error = '';
        this.status = 'Posting…';
        try {
            await postMessage({ recordId: this.recordId, message: this.message.trim() });
            form.reset();
            this.message = '';
            this.status = 'Post published. Refresh the feed to see it.';
        } catch (error) {
            this.error = error.body?.message || 'Could not publish the post.';
            this.status = '';
        } finally {
            this.busy = false;
        }
    }
}
