import express from "express";
import { FriendController } from "../controllers";
import { requiresClientAuthentication } from "../middleware/authentication";


const router = express.Router();

router.get("/", requiresClientAuthentication, FriendController.getFriends);
router.get("/requests", requiresClientAuthentication, FriendController.getFriendRequests);
router.get("/strangers", requiresClientAuthentication, FriendController.getValidPlayersToSendFriendRequest);

router.post("/add", requiresClientAuthentication, FriendController.sendFriendRequest);
router.post("/accept", requiresClientAuthentication, FriendController.acceptFriendRequest);
router.post("/decline", requiresClientAuthentication, FriendController.declineFriendRequest);

router.delete("/remove", requiresClientAuthentication, FriendController.removeFriend);

export default router;