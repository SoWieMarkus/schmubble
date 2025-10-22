import type { Routes } from "@angular/router";
import { AuthenticationGuard } from "./authentication.guard";
import { ProfilePageComponent } from "./pages/profile-page/profile-page.component";
import { LandingPageComponent } from "./pages/landing-page/landing-page.component";

export const routes: Routes = [
    {
        path: "profile/:userID",
        component: ProfilePageComponent,
        title: "Schmubble: Profile",
    },
    {
        path: "",
        title: "Schmubble",
        component: LandingPageComponent,
    },
    {
        path: "**",
        redirectTo: "/",
        pathMatch: "full",
    },
];
