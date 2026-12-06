import {Component, Input, OnInit, signal} from "@angular/core";
import {StashService} from "../stash-service/stash.service";
import {StashReport} from "../stash-service/types";
import {PageState} from "../page-state";
import {RouterLink} from "@angular/router";
import {DatePipe} from "@angular/common";

@Component({
    imports: [RouterLink, DatePipe],
    selector: "app-stash-reports",
    styleUrl: "./stash-reports.css",
    templateUrl: "./stash-reports.html",
})
export class StashReports implements OnInit {
    @Input() date!: string;

    public st = signal<PageState<StashReport[]>>({state: "LOADING"});

    constructor(private readonly stashSvc: StashService) {}

    ngOnInit() {
        this.stashSvc
            .getStashReports(this.date)
            .then((r) => {
                this.st.set({state: "LOADED", data: r});
            })
            .catch((e) => {
                this.st.set({state: "ERROR", error: e});
            });
    }

    public contents(r: StashReport): string {
        const a = [];
        if (r.beerLeft) {
            a.push("beer");
        }
        if (r.ciderLeft) {
            a.push("cider");
        }
        if (r.softLeft) {
            a.push("soft-drinks");
        }
        if (r.otherLeft) {
            a.push("other-drinks");
        }
        if (r.snacksLeft) {
            a.push("snacks");
        }

        switch (a.length) {
            case 0:
                return "nothing";
            case 1:
                return a[0];
            case 2:
                return a.join(" and ");
        }

        const pop = a.pop();
        return a.join(", ") + " and " + pop;
    }
}
