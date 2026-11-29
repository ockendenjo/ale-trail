import {Component, Input} from "@angular/core";
import {RouterLink} from "@angular/router";
import {ShortStash, UIShortStash} from "../stash-service/types";
import {DatePipe, NgClass} from "@angular/common";

@Component({
    imports: [RouterLink, NgClass, DatePipe],
    selector: "app-card",
    styleUrl: "./card.component.css",
    templateUrl: "./card.component.html",
})
export class CardComponent {
    @Input() card!: UIShortStash;

    public getLink(c: ShortStash): string | undefined {
        if (!c.locked) {
            return c.date;
        }
        if (c.locked && (c.hostNeeded || c.hasKey)) {
            return c.date + "/stasher";
        }
        return undefined;
    }
}
