import {Component, Input, OnInit, signal} from "@angular/core";
import {StashService} from "../stash-service/stash.service";
import {StashReport} from "../stash-service/types";
import {PageState} from "../page-state";

@Component({
    imports: [],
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
}
