import express from "express";
import { ProfilePictureController } from "../controllers";
import { requiresClientAuthentication } from "../middleware/authentication";


const router = express.Router();

router.get("/", requiresClientAuthentication, ProfilePictureController.getProfilePictures);
router.get("/default", ProfilePictureController.getDefaultPicture);
router.get("/:name", ProfilePictureController.getProfilePicture);

export default router;