import {ComponentFixture, TestBed} from "@angular/core/testing";
import {StashReports} from "./stash-reports";

describe("StashReports", () => {
    let component: StashReports;
    let fixture: ComponentFixture<StashReports>;

    beforeEach(async () => {
        await TestBed.configureTestingModule({
            imports: [StashReports],
        }).compileComponents();

        fixture = TestBed.createComponent(StashReports);
        component = fixture.componentInstance;
        await fixture.whenStable();
    });

    it("should create", () => {
        expect(component).toBeTruthy();
    });
});
