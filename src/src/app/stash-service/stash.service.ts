import {Injectable} from "@angular/core";
import {
    FullStash,
    PreviousLocations,
    ReportFile,
    StashReport,
    StashDetails,
    Stasher,
    StasherResponse,
    StashList,
    UIShortStash,
} from "./types";
import {KeyService} from "../key-service/key.service";

@Injectable({providedIn: "root"})
export class StashService {
    constructor(private readonly keySvc: KeyService) {}

    public async listStashes(): Promise<UIShortStash[]> {
        const r = await fetch("/api/stashes");
        const j = (await r.json()) as StashList;
        const datesWithKey = this.keySvc.getDatesWithKey();

        return j.stashes.map((i) => {
            const hasKey = datesWithKey.has(i.date);
            const displayImage = this.getRandomImage();
            const displayClass = this.getRandomClass();
            return {...i, hasKey, displayImage, displayClass};
        });
    }

    public async getStash(date: string): Promise<FullStash> {
        const r = await fetch(`/api/stashes/${date}`);
        return await r.json();
    }

    public async headStash(date: string): Promise<boolean> {
        const key = this.keySvc.getKey(date);
        try {
            const res = await fetch(`/api/stashes/${date}?key=${key}`, {method: "HEAD"});
            return res.status === 204;
        } catch {
            return false;
        }
    }

    public setStasher(date: string, stasher: Stasher) {
        return fetch(`/api/stashes/${date}/stasherV2`, {method: "POST", body: JSON.stringify(stasher)}).then(
            async (r) => {
                if (r.status === 200) {
                    const res = (await r.json()) as StasherResponse;
                    this.keySvc.setKey(res.date, res.key);
                }
                return r;
            },
        );
    }

    public async setDetails(date: string, details: StashDetails) {
        const key = this.keySvc.getKey(date);
        return fetch(`/api/stashes/${date}/location?key=${key}`, {
            method: "PUT",
            body: JSON.stringify(details),
        });
    }

    public deleteStasher(date: string, key: string): Promise<void> {
        return fetch(`/api/stashes/${date}/stasherV2?key=${key}`, {method: "DELETE"}).then(() => {
            this.keySvc.removeKey(date);
        });
    }

    public getStashReports(date: string): Promise<StashReport[]> {
        return fetch(`/api/stashes/${date}/reports`)
            .then((r) => r.json())
            .then((j: ReportFile) => {
                const a = j.reports;
                a.sort((b, c) => {
                    return b.dateTime > c.dateTime ? -1 : 1;
                });
                return a;
            });
    }

    public logStashReport(date: string, report: StashReport) {
        return fetch(`/api/stashes/${date}/reports`, {method: "PUT", body: JSON.stringify(report)});
    }

    private getRandomImage(): string {
        const r = Math.random();
        if (r < 0.25) {
            return "bottles.png";
        }
        if (r < 0.5) {
            return "cans.png";
        }
        if (r < 0.75) {
            return "pints.png";
        }
        return "kegs.png";
    }

    private getRandomClass(): string {
        const r = Math.random();
        const d = Math.floor(r * 8);
        return "fill" + String(d);
    }

    getPreviousLocations(): Promise<PreviousLocations> {
        return fetch("/api/stashes/locations", {method: "GET"}).then((r) => r.json());
    }
}
