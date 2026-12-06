import {Component, signal} from "@angular/core";
import {ActivatedRoute, Router} from "@angular/router";
import {StashService} from "../stash-service/stash.service";
import {take} from "rxjs";
import {FormBuilder, FormGroup, ReactiveFormsModule, Validators} from "@angular/forms";
import {NgClass} from "@angular/common";
import {StashReport} from "../stash-service/types";

@Component({
    imports: [ReactiveFormsModule, NgClass],
    selector: "app-report-page",
    styleUrl: "./report-page.css",
    templateUrl: "./report-page.html",
})
export class ReportPage {
    public date: string = "";
    public st = signal<PageState>("READY");
    public reportForm: FormGroup;

    constructor(
        ar: ActivatedRoute,
        formBuilder: FormBuilder,
        private readonly stashSvc: StashService,
        private readonly router: Router,
    ) {
        ar.params.pipe(take(1)).subscribe((x) => {
            this.date = x["date"];
        });

        const now = new Date();
        const date = now.toISOString().substring(0, 10);
        const time = now.toISOString().substring(11, 16);

        this.reportForm = formBuilder.group({
            name: ["", Validators.required],
            date: [date, Validators.required],
            time: [time, Validators.required],
            beerLeft: [false],
            ciderLeft: [false],
            softLeft: [false],
            otherLeft: [false],
            snacksLeft: [false],
        });
    }

    public submit(): void {
        const v = this.reportForm.value;

        const dateTime = this.buildDateTime(v.date, v.time);

        const report: StashReport = {
            name: v.name,
            dateTime: dateTime,
            beerLeft: v.beerLeft,
            softLeft: v.softLeft,
            otherLeft: v.otherLeft,
            ciderLeft: v.ciderLeft,
            snacksLeft: v.snacksLeft,
        };

        this.st.set("SAVING");

        this.stashSvc
            .logStashReport(this.date, report)
            .then(() => {
                this.router.navigate([this.date]);
            })
            .catch(() => {
                this.st.set("ERROR");
            });
    }

    private buildDateTime(date: string, time: string): string {
        if (time.length < 8) {
            time += ":00";
        }
        return date + "T" + time + "Z";
    }
}

type PageState = "READY" | "SAVING" | "ERROR";
