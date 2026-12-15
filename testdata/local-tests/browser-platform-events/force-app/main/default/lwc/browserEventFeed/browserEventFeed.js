import { LightningElement } from 'lwc';
import { subscribe, unsubscribe } from 'lightning/empApi';
import publish from '@salesforce/apex/BrowserEventController.publish';

const committedChannel = '/event/BrowserCommitted__e';
const immediateChannel = '/event/BrowserImmediate__e';

export default class BrowserEventFeed extends LightningElement {
    committed = [];
    immediate = [];
    subscriptions = [];
    message = '';
    status = '';
    subscribed = false;

    get unsubscribed() {
        return !this.subscribed;
    }

    async start() {
        try {
            this.subscriptions.push(await subscribe(committedChannel, -1, (response) => {
                this.committed = [...this.committed, this.eventRow(response)];
            }));
            this.subscriptions.push(await subscribe(immediateChannel, -1, (response) => {
                this.immediate = [...this.immediate, this.eventRow(response)];
            }));
            this.subscribed = true;
            this.status = 'Subscribed';
        } catch (error) {
            this.status = error.message;
        }
    }

    async stop() {
        await Promise.all(this.subscriptions.map((subscription) => unsubscribe(subscription)));
        this.subscriptions = [];
        this.subscribed = false;
        this.status = 'Unsubscribed';
    }

    eventRow(response) {
        return { id: response.data.event.replayId, message: response.data.payload.Message__c };
    }

    changeMessage(event) {
        this.message = event.target.value;
    }

    commit() {
        return this.send('commit');
    }

    rollback() {
        return this.send('rollback');
    }

    fail() {
        return this.send('fail');
    }

    failJob() {
        return this.send('failedJob');
    }

    async send(outcome) {
        try {
            await publish({ message: this.message, outcome });
            this.status = `Finished: ${this.message}`;
        } catch (error) {
            this.status = error.body?.message || error.message;
        }
    }
}
