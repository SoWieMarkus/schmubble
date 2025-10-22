import { Component } from "@angular/core";
import { TranslatePipe } from "@ngx-translate/core";
import { MatAnchor, MatButtonModule } from "@angular/material/button";
import { RouterLink } from "@angular/router";

@Component({
	selector: "app-landing-page",
	imports: [TranslatePipe, MatAnchor, MatButtonModule, RouterLink],
	templateUrl: "./landing-page.component.html",
	styleUrl: "./landing-page.component.scss",
})
export class LandingPage { }
