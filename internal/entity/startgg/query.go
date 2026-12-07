package startgg

const (
	GetConnectionsBracket = `
	query getConnectionsBracket($phaseGroupId: ID!, $page:Int!, $perPage:Int!){
		phaseGroup(id:$phaseGroupId){
			id
			displayIdentifier
			phase {
				id
				name
				groupCount
			}
			sets(
				page: $page
				perPage: $perPage
				sortType: STANDARD
			){
			pageInfo{
				total
			}
			nodes{
				id
				round
				winnerId
				entrant1Source {
					type
					typeId
					condition
				}
				entrant2Source {
					type
					typeId
					condition
				}
				}
			}
		}
	}
	`
	GetSetsWithScore = `
	query getSetsWithScore($phaseGroupId: ID!, $page:Int!, $perPage:Int!){
		phaseGroup(id: $phaseGroupId) {
			id
			sets(
				page: $page
				perPage: $perPage
				sortType: STANDARD
			) {
				pageInfo {
					total
				}
				nodes {
					id
					state
					stream {
						streamSource
					}
					fullRoundText
					round
					slots {
						seed {
							id
							progressionSource {
								originPhaseGroup {
									id
									displayIdentifier
									phase {
										id
										name
										groupCount
									}
								}
							}
						}
						entrant {
							id
							participants {
								prefix
								gamerTag
							}
						}
						standing {
							stats {
								score {
									value
								}
							}
						}
					}
					winnerProgressionSeed {
						id
						phaseGroup {
							id
							displayIdentifier
							phase {
								id
								name
								groupCount
							}
						}
					}
					loserProgressionSeed {
						id
						phaseGroup {
							id
							displayIdentifier
							phase {
								id
								name
								groupCount
							}
						}
					}
				}
			}
		}
	}
	`
	GetUserBySlug = `
	query getUserBySlug($userSlug: String!) {
		user(slug: $userSlug) {
			id
			slug
			email
			authorizations(types: [DISCORD]) {
				id
				type
				externalUsername
			}
			player {
				id
				gamerTag
			}
		}
	}
	`
	GetListPhaseGroups = `
	query getListPhaseGroups($slug: String, $states: [Int]) {
		event(slug: $slug) {
			id
			name
			phaseGroups {
				id
				sets (
					filters: {state: $states}
				){
					pageInfo{
						total
					}
				}
			}
		}
	}
	`
	GetTournament = `
	query getTournament($tourneySlug:String!) {
		tournament(slug: $tourneySlug) {
			id
			name
			state
		}
	}
	`
	GetPhaseGroupState = `
	query getPhaseGroupState($phaseGroupId: ID!){
		phaseGroup(id:$phaseGroupId){
			id
			state
		}
	}
	`
	GetPhaseGroupSets = `
	query getSets($phaseGroupId: ID!, $page:Int!, $perPage:Int!, $states: [Int]){
		phaseGroup(id:$phaseGroupId){
			id
			sets(
				page: $page
				perPage: $perPage
				sortType: STANDARD
				filters: {state: $states}
			){
			pageInfo{
				total
			}
			nodes{
					id
					state
					stream {
						streamName
						streamSource
					}
					fullRoundText
        			round
					slots{
						entrant{
							id
							participants {
								gamerTag
								connectedAccounts
								user {
									id
									slug
									email
									authorizations(types: DISCORD) {
										externalUsername
									}
								}
							}
						}
					}
				}
			}
		}
	}
	`
)
