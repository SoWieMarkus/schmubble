import express from "express";
import { FriendController } from "../controllers";
import { requiresUserAuthentication } from "../middleware/authentication";


const router = express.Router();

router.get("/", requiresUserAuthentication, FriendController.getFriends);
router.get("/requests", requiresUserAuthentication, FriendController.getFriendRequests);
router.get("/strangers", requiresUserAuthentication, FriendController.getValidPlayersToSendFriendRequest);

router.post("/add", requiresUserAuthentication, FriendController.sendFriendRequest);
router.post("/accept", requiresUserAuthentication, FriendController.acceptFriendRequest);
router.post("/decline", requiresUserAuthentication, FriendController.declineFriendRequest);

router.delete("/remove", requiresUserAuthentication, FriendController.removeFriend);

export default router;