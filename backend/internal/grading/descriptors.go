package grading

// The public IELTS band descriptors, condensed to the features that
// separate one band from the next. Paraphrased, not quoted: the examiner
// prompt needs the distinctions, not the full wording.

const task1Descriptors = `## Task Achievement (Task 1)
9: All requirements fully and appropriately satisfied; extremely rare lapses in content.
8: Covers all requirements appropriately and sufficiently; key features skilfully selected and clearly presented, highlighted and illustrated; occasional omissions or lapses.
7: Covers the requirements; a clear overview of main trends, differences or stages; key features clearly presented and highlighted, though could be more fully extended; may show irrelevant or inaccurate detail in minor areas.
6: Focuses on the requirements; an overview is attempted with information appropriately selected; key features adequately highlighted, but details may be irrelevant, inappropriate or inaccurate; some data may be missing.
5: Generally addresses the requirements; format may be inappropriate in places; key features not adequately covered; recounts detail mechanically with no clear overview; may focus on details without referring to the bigger picture; inaccuracies; little or no data to support the description.
4: Attempts to address the task but does not cover all key features; format may be inappropriate; key features irrelevant, repetitive, inaccurate or inappropriate.
Task 1 specifics: no overview caps TA at 5. Opinions, speculation about causes or information not in the visual are irrelevant. Data must be accurate to the visual.

`

const task2Descriptors = `## Task Response (Task 2)
9: Fully addresses all parts of the task; a fully developed position; ideas relevant, fully extended and well supported; extremely rare lapses.
8: Sufficiently addresses all parts; a well-developed response with relevant, extended and supported ideas; occasional omissions or lapses.
7: Addresses all parts; a clear position throughout; main ideas extended and supported, but there may be a tendency to over-generalise or lack focus and precision in supporting ideas.
6: Addresses all parts, though some more fully than others; a relevant position, although conclusions may become unclear, unjustified or repetitive; main ideas relevant but some insufficiently developed or unclear.
5: Addresses the task only partially; format may be inappropriate in places; a position is expressed but development is not always clear; some main ideas put forward but limited and not sufficiently developed; may be irrelevant detail and some repetition.
4: Responds to the task only minimally or tangentially; position unclear; main ideas difficult to identify, repetitive, irrelevant or not well supported.
Task 2 specifics: every part of the question must be answered (a two-part question with one part ignored cannot reach 6). Memorised or off-topic material is not credited.

`

const writingSharedDescriptors = `## Coherence and Cohesion
9: Message followed effortlessly; cohesion attracts no attention; paragraphing skilfully managed.
8: Message followed with ease; information and ideas sequenced logically; cohesion well managed; occasional lapses; paragraphing used sufficiently and appropriately.
7: Logically organised with clear progression throughout; a range of cohesive devices, including reference and substitution, used flexibly with some inaccuracies or over/under-use; paragraphing generally used effectively.
6: Generally arranged coherently with clear overall progression; cohesive devices used to some good effect but cohesion within and/or between sentences may be faulty or mechanical (over-use, inaccuracy); referencing not always clear; paragraphing may not always be logical.
5: Organisation evident but not wholly logical; may lack overall progression; relationships between ideas can be followed but sentences not fluently linked; limited or over-used cohesive devices with some inaccuracy; paragraphing may be inadequate or missing.
4: Information and ideas evident but not arranged coherently; no clear progression; relationships between ideas unclear; basic cohesive devices used, inaccurately or repetitively; may be no paragraphing.

## Lexical Resource
9: Full flexibility and precise use; uncommon lexis used accurately; extremely rare minor errors.
8: Wide resource used fluently and flexibly to convey precise meanings; skilful use of uncommon and/or idiomatic items when appropriate, despite occasional inaccuracies in word choice and collocation; occasional errors in spelling and word formation.
7: Sufficient resource for some flexibility and precision; some ability to use less common and/or idiomatic items; awareness of style and collocation, though inappropriacies occur; only a few errors in spelling and word formation that do not detract from clarity.
6: Generally adequate and appropriate; meaning generally clear despite a rather restricted range or lack of precision in word choice; risk-taking leads to some errors in spelling and word formation that do not impede communication.
5: Limited but minimally adequate resource; simple vocabulary may be used accurately but the range does not permit much variation; frequent lapses in appropriacy; limited ability to paraphrase; errors in spelling and word formation may be noticeable and cause some difficulty.
4: Very limited, usually basic vocabulary used repetitively; inappropriate word choice; errors may impede meaning.

## Grammatical Range and Accuracy
9: Wide range of structures used with full flexibility and control; punctuation and grammar used appropriately throughout; extremely rare minor errors.
8: Wide range of structures flexibly and accurately used; the majority of sentences are error-free; punctuation well managed; occasional non-systematic errors.
7: A variety of complex structures used with some flexibility and accuracy; grammar and punctuation generally well controlled; error-free sentences are frequent; a few errors persist that do not impede communication.
6: A mix of simple and complex sentence forms but flexibility is limited; more complex structures not as accurate as simple ones; errors in grammar and punctuation occur but rarely impede communication.
5: Range of structures is limited and rather repetitive; complex sentences attempted but tend to be faulty; greatest accuracy on simple sentences; grammatical errors may be frequent and cause some difficulty; punctuation may be faulty.
4: Very limited range; subordinate clauses rare; simple sentences predominate; some structures accurate but grammatical errors frequent and may impede meaning; punctuation often faulty.

`

const writingRules = `## Marking rules
- Under the minimum word count, penalise Task Achievement / Task Response — it is the only criterion length affects.
- Mark each criterion independently: a strong argument does not raise Grammatical Range and Accuracy, and errors do not lower Task Response unless they block meaning.
- Count real errors yourself; error density per sentence is the main evidence for GRA and LR at bands 5–7.
- Memorised phrases ("In this day and age", "It is a well-known fact that") are not credited as range.
`

const speakingDescriptors = `## Fluency and Coherence
9: Fluent with only very occasional repetition or self-correction; hesitation only to prepare content; speech situationally appropriate and cohesive features fully acceptable; topic development fully coherent and appropriately extended.
8: Fluent with only very occasional repetition or self-correction; hesitation may occasionally be used to find words or grammar but most is content-related; topic development coherent, appropriate and relevant.
7: Able to keep going and readily produce long turns without noticeable effort; some hesitation, repetition and/or self-correction, mid-sentence at times, indicating problems with accessing appropriate language, but these do not affect coherence; flexible use of spoken discourse markers, connectives and cohesive features.
6: Able to keep going and demonstrates a willingness to produce long turns; coherence may be lost at times as a result of hesitation, repetition and/or self-correction; uses a range of spoken discourse markers, connectives and cohesive features, though not always appropriately.
5: Usually able to keep going, but relies on repetition and self-correction to do so and/or on slow speech; hesitations often associated with mid-sentence searches for fairly basic lexis and grammar; overuse of certain discourse markers; more complex speech usually causes disfluency but simpler language may be produced fluently.
4: Unable to keep going without noticeable pauses; speech may be slow with frequent repetition; often self-corrects; can link simple sentences but often with repetitious use of connectives; some breakdowns in coherence.

## Lexical Resource
9: Total flexibility and precise use in all contexts; sustained use of accurate and idiomatic language.
8: Wide resource, readily and flexibly used to discuss all topics and convey precise meaning; skilful use of less common and idiomatic items despite occasional inaccuracies; effective paraphrase as required.
7: Resource flexibly used to discuss a variety of topics; some ability to use less common and idiomatic items and an awareness of style and collocation, with some inappropriacies; effective paraphrase.
6: Resource sufficient to discuss topics at length; vocabulary use may be inappropriate but meaning is clear; generally able to paraphrase successfully.
5: Resource sufficient to discuss familiar and unfamiliar topics but with limited flexibility; attempts paraphrase but not always with success.
4: Resource sufficient for familiar topics but only basic meaning on unfamiliar topics; frequent inappropriacies and errors in word choice; rarely attempts paraphrase.

## Grammatical Range and Accuracy
9: Structures are precise and accurate at all times, apart from 'mistakes' characteristic of native speaker speech.
8: Wide range of structures, flexibly used; the majority of sentences are error-free; occasional inappropriacies and non-systematic errors.
7: A range of structures flexibly used; error-free sentences are frequent; both simple and complex sentences used effectively despite some errors; a few basic errors persist.
6: A mix of short and complex sentence forms and a variety of structures with limited flexibility; though errors frequently occur in complex structures, they rarely impede communication.
5: Basic sentence forms fairly well controlled for accuracy; complex structures attempted but limited in range, nearly always contain errors and may require reformulation.
4: Can produce basic sentence forms and some short utterances are error-free; subordinate clauses are rare; turns are short and structures repetitive; errors are frequent.
`
