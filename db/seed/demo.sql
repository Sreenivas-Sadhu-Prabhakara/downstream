-- Demo seed: two traces of one made-up workbook, so a first run, a screenshot
-- and the explainer's worked example have something to show.
--
-- Applied ONLY when the server is started with --seed=demo, after the reference
-- seed. With no --seed=demo these tables stay empty.
--
-- Every row is self-evidently fictional: the references start with DEMO-, the
-- titles say so, the workbook is called sample-model.xlsx and its sheets are
-- called Inputs, Model and Summary. The interface shows a SAMPLE marker while
-- any of these rows are present. A demo row presented as real is a false claim.
--
-- These rows are source = 'user'. They stand for somebody's own traces, not for
-- shipped defaults, so the reference seed never treats them as its own.
--
-- The findings below are not typed out by hand. They are what backend/domain's
-- tracer produces for the workbook stored beside them, and TestDemoSeed in
-- backend/store re-derives them from the stored bytes on every run: if the
-- tracer changes and this file does not, the suite goes red rather than the
-- sample quietly becoming a fiction about what the app does.
--
-- The workbook is stored base64-encoded, because the column is TEXT and a
-- workbook is a ZIP archive. It is the same workbook backend/domain builds from
-- its parts, and a test compares the two byte for byte.
--
-- The title, what the construct leaves open and the guidance are SELECTed out of
-- construct_rule rather than written out here, so a sample finding cannot say
-- something the corpus does not.

INSERT INTO trace_run (profile_id, reference, title, workbook_name, workbook_b64,
                       traced_on, selection_text, sheet_count, formula_count,
                       downstream_count, unfollowed_count, terminal_count,
                       hidden_count, complete, source)
VALUES (1, 'DEMO-0001', 'Sample: everything downstream of one input cell', 'sample-model.xlsx',
        'UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAATAAAAW0NvbnRlbnRfVHlwZXNdLnhtbMyUwY7TMBCG7/sUka+r2t1FQgg13cMunBBwWB5g1pkkVuyx5Zmm6dujJFC1qFBQK7GnP5HH//fJlrx6GIIveszsIpXqTi9VgWRj5agp1bfnj4t3qmABqsBHwlLtkNXD+mb1vEvIxRA8calakfTeGLYtBmAdE9IQfB1zAGEdc2MS2A4aNPfL5VtjIwmSLGTsUOub1RPWsPFSfBgEaTbJ6FkVj/PkCCsVpOSdBXGRTE/VL5jFD4TO6KcZbl3i2yF4ZU4jxqXfE35u/NJjzq7C4itk+QwBS2UGb7Yxdy8xdvrPLSc8Y107i1W0m4AkmlNGqLhFlOD1lDqAo9u/EJim2Uxxd2WTff+/ity/FpE3/0tE4MUjz3Hta5lKzwnYFrLwHJcLVBm2jprg9VR4Dp5cH+URbIsHn09YO3Ij8HKf4wM5xTiniINgJvCfHHV89Hdtu8PuvZWZHs/19wAAAP//UEsHCNBsy99eAQAAfAUAAFBLAwQUAAgACAAAAAAAAAAAAAAAAAAAAAAACwAAAF9yZWxzLy5yZWxzjM8xTsQwEIXhfk9hTU+cpUAIxdkGIW2LwgEGZ5JYsWcsjwHv7WkhoqB/+p7+4dJSNJ9UNAg7OHc9GGIvc+DVwdv0cvcIRivyjFGYHNxI4TKehleKWIOwbiGraSmyOthqzU/Wqt8ooXaSiVuKi5SEVTspq83od1zJ3vf9gy0/DTig5jo7KNf5DGa6ZfoPLssSPD2L/0jE9Y+PwwLMhGWl6qBF+yVlfxfZu5Yi2PE02F+J43cAAAD//1BLBwh+b8CFuAAAACoBAABQSwMEFAAIAAgAAAAAAAAAAAAAAAAAAAAAABoAAAB4bC9fcmVscy93b3JrYm9vay54bWwucmVsc7zSwUoDMRAG4LtPEebuZncrItK0FxEKnmR9gLA7uxs2mQmZqOnbCx5sK1o8SE+Bn/DPBzPrbQlevWESx2SgqWpQSD0PjiYDL93j9R0oyZYG65nQwB4Ftpur9TN6mx2TzC6KKsGTGJhzjvdaSz9jsFJxRCrBj5yCzVJxmnS0/WIn1G1d3+p03AHfStVuMJB2QwOq20f8SzmPo+vxgfvXgJR/mKHfOS0yI2ZQnU0TZgNfkejPp6lK8KB/0bQX1rRnNasLa1ZnNTf/qcGSMZH1T46WA+g4Pf1zWJs+Oc3NRwAAAP//UEsHCIxkwPLjAAAA4gIAAFBLAwQUAAgACAAAAAAAAAAAAAAAAAAAAAAAFAAAAHhsL2NoYXJ0cy9jaGFydDEueG1sTI/dToQwEIXveQpsuJXiJhrTABvXxAdw9QHGMvwknSmZdlf27U0xiDft15PTr536uJDLryhh8tyoh7JSObL13cRDoz4/3u6fVR4icAfOMzbqhkEd26y2xo4g8TyDxXwhx8HYRo0xzkbrYEckCKWfkRdyvReCGEovg+4EviceyOlDVT3pVaJ2X1tbMzsfXwQh8RfI65YHlLV4BZeOfKF37BP17flCBHK7K07FwRSn4rHWKU7rVtO/F7MEyZT23a7/P6u3z2R/uM7Z/gQAAP//UEsHCEX7trLPAAAALgEAAFBLAwQUAAgACAAAAAAAAAAAAAAAAAAAAAAAIgAAAHhsL2V4dGVybmFsTGlua3MvZXh0ZXJuYWxMaW5rMS54bWxMzTGuwjAMANC9p4i8/6afASHUtBIDEyMcwGpNGzW2qzhC4fasvcB7/Vg5uQ9liyoB/tsOHMmkc5QlwOt5/7uAs4IyY1KhAF8yGIemp1ooC6ZHlM1VTmIB1lL2q/c2rcRore4kldNbM2OxVvPibc+Es61EhZM/dd3ZM0aBA3hT3fzQ9P44DL8AAAD//1BLBwiMSKRUjAAAAKgAAABQSwMEFAAIAAgAAAAAAAAAAAAAAAAAAAAAACcAAAB4bC9waXZvdENhY2hlL3Bpdm90Q2FjaGVEZWZpbml0aW9uMS54bWxsj89KAzEQxu/7FGHubrY9iJQkRVq8eVIfICSz3WAyE5Jp3b69WEQ89PbB94+f2a8lqwu2npgsbMYJFFLgmOhk4eP95eEJVBdP0WcmtHDFDns3mJouLAcfFjzinChJYlJrydQtLCJ1p3UPCxbfR65Ia8kzt+Klj9xOuteGPvYFUUrW22l61MUnAtUwcIsHPpNYmMANJvx8vPG5BVRyrWjhi9vnrQrO/OnfRMPZwvNmd9xOoG6GhVeOmEE7o/9tucHoewzuOwAA//9QSwcIlqQ7P8kAAAASAQAAUEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAUAAAAeGwvdGFibGVzL3RhYmxlMS54bWxkzsFqwzAQBNB7vkLsvZbtQyjBckgLOebQph+g2ptYIO0a7bpx/r4YGnDocYbHMM1+TtH8YJbA5KAqSjBIHfeBrg6+zseXVzCinnofmdDBHQX27aZR/x3RzCmSOBhUx5210g2YvBQ8Is0pXjgnr1JwvloZM/peBkRN0dZlubXJBwITegcVGPIJHZyX0QpMH2SM/n56KjNeHBzq3dsWjLL6KB98+xz4Rg5KaDeNn5SPISrmtbWPs+8cp0RiOp5IHdTQrvvnI4e0ILD/Sf0gJ1ZcgF2Pt5u/3P4GAAD//1BLBwjEQbCs3QAAAFkBAABQSwMEFAAIAAgAAAAAAAAAAAAAAAAAAAAAAA8AAAB4bC93b3JrYm9vay54bWyUkl2L1DAUhu/3V2QOuRJsmlkRKW2X6uIyF4qw6/USm9NpmHyUnNTp/HuhM6O1Crp3SXjOkzcvKe8mZ9l3jGSCr0BmOTD0bdDG7yv4+vTx9TtglJTXygaPFZyQ4K6+KY8hHr6FcGCTs54q6FMaCiGo7dEpysKAfnK2C9GpRFmIe0FDRKWpR0zOim2evxVOGQ9nQxH/xxG6zrR4H9rRoU9nSUSrkgmeejMQ1DflfAVdF8wrhxXs/DAmAjaf7XQFElgsjK4g7rQEscI/BY12QW8X9PYP+nF0TsXTgr9d8LczL37G0tgZj/qzcrjaXnTvFeGcF+pz7A3/wN+UYkH+de4hhmPqH0Yk+m3ylczkv6efJ+td9iUan56biAqYDa2yj78qqC/v3PCGy4Lfc5m/TPtkkkVaiyXUc90b3hS8WRvFqi5x/Xn1jwAAAP//UEsHCNYUmPlLAQAAvAIAAFBLAwQUAAgACAAAAAAAAAAAAAAAAAAAAAAAIwAAAHhsL3dvcmtzaGVldHMvX3JlbHMvc2hlZXQyLnhtbC5yZWxzjM+xTsQwEATQ/r7C2h47oUAIxbkGIV2LwgcsziaxsHctr0HJ31NAAYji2hnpjWY47zmZD6oahT30tgNDHGSOvHp4mZ5u7sFoQ54xCZOHgxTO42l4poQtCusWi5o9J1YPW2vlwTkNG2VUK4V4z2mRmrGplbq6guENV3K3XXfn6k8D/qDmMnuol7kHMx2FrsFlWWKgRwnvmbj9s+EaviYCM2FdqXmw9iv5Lnq75wRuPA3u173xMwAA//9QSwcICkZha7kAAAAmAQAAUEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAYAAAAeGwvd29ya3NoZWV0cy9zaGVldDEueG1snJTfbpswFIfv+xTUi6a0y2KghE4MqNJA2mj9tya9qqrJA1PQsI1sp6FvP4EDaUGZtl0lgu98v+Ojg92zkuTaC+YiY9QDxlgHGqYRizP67IGH1fzzF6AJiWiMckaxB16xAGf+gbth/JdIMZZaSXIqPJBKWTgQiijFBIkxKzAtSZ4wTpAUY8afoSg4RnFdRHJo6roNCcooUAaH/42DJUkW4YBFa4KpVBKOcyQzRkWaFQL4B24dESCJ/AOXs43GPWBVz6Pq38wCvvviG7ruwhffhVHzIqheJP7MOjZdmFSM2WPCmtGkB0SKOI6BxnFSPXbCU6CJzAM68AezwZ8cc5WzuAkW9+FsNQQLWqylOJyBj4gUX62jbWW/wwtVeTufL8PVsIoZ6SN9P3/Zdos4R6/bZi8t59IG/vLhulY4g9nAbhwnJ13HonXESKIV+pnjrWdhOQsbaLE0g+rYWix5/cuNesiw8nVt39QJHo2nO55FWBwOpgOj6b/DXm3nVE/HWa4JQfz1cNrgXfW1wqtj1V0aj1PC1lQ+He0puNkVfLc+7KNuFfWjzBM6vgpXw3JkjMpjs+HNDn/3jp9enwfTIRqhY/NoaOyruVc150jg+rSf2pHo3aEsFXrB2UamF2ssRIMabzqHnG12uz/Z7f4E9Fi1+5NaG1httNmLDifd3Vf7Dntr/j7e3sXbKt7sfVb2/6lPW3V4+o8G+PaSgO1t5v8OAAD//1BLBwj2oCrDIwIAABEFAABQSwMEFAAIAAgAAAAAAAAAAAAAAAAAAAAAABgAAAB4bC93b3Jrc2hlZXRzL3NoZWV0Mi54bWyMk81u2zAQhO9+CnYPRX9SU7KdoHApBkEMAz4UKNqkd5ZcWUQpUl1S/nn7QrItJ00N5DaiNN/OjkBxu6sd2yBFG3wB+TgDhl4HY/26gMeH5afPwGJS3igXPBawxwi3ciS2gX7HCjGxXe18LKBKqZlzHnWFtYrj0KDf1a4MVKsUx4HWPDaEyvSm2vFJlt3wWlkPB8KcXsMIZWk1LoJua/TpACF0KtngY2WbCHIk+hELlZQcCQpbRgVMQArdibtOlXLlmzbFN/ezj0e1mAleSrGR0ywTfCMF11JwCtszYzowpj3jx+PXdyfO/P79yT+95J8N/lnvv5t8mBxNNxeHXg+m60Pw5TBz9talL3mWXeVX2Wn6Cwx/WoZRSf1UzppDX0yH1qcCcpD/vGJp32AB2yo4BBYaJJUCFbAmVAnpoVIeWPxDWJ4aDVS3TuVdgEEL/pz64iDKkdDBG9s9KLfsf3Syfn1mz/u9dfm9dXhMpdG5VQRmduXKFJABa8gGsmnfrXIh7RDxScKuqB7cif/FkCOR1C+H3xSlZ20Np4zm1hRAK5MDl4KfP++6Hy6J/BsAAP//UEsHCJDF+TaxAQAAaAMAAFBLAwQUAAgACAAAAAAAAAAAAAAAAAAAAAAAGAAAAHhsL3dvcmtzaGVldHMvc2hlZXQzLnhtbEzOQUvEMBAF4Ht/RZyjYCdWEJXJLIp486Y/ILTTbTHJlCS09d/L9iB7+3jwHo9OewxmlVxmTQ7uWwtGUq/DnM4Ovr8+7p7AlOrT4IMmcfArBU7c0Kb5p0wi1ewxpOJgqnV5QSz9JNGXVhdJewyj5uhraTWfsSxZ/HCUYsDO2keMfk7ADR3hu6+eG8q6meygA6b+greLRv7UQcLNa3f7QDgyrfxsLeHKhD0TZt24Ibzewf+L/BcAAP//UEsHCBrUO6y5AAAA5gAAAFBLAQIUABQACAAIAAAAAADQbMvfXgEAAHwFAAATAAAAAAAAAAAAAAAAAAAAAABbQ29udGVudF9UeXBlc10ueG1sUEsBAhQAFAAIAAgAAAAAAH5vwIW4AAAAKgEAAAsAAAAAAAAAAAAAAAAAnwEAAF9yZWxzLy5yZWxzUEsBAhQAFAAIAAgAAAAAAIxkwPLjAAAA4gIAABoAAAAAAAAAAAAAAAAAkAIAAHhsL19yZWxzL3dvcmtib29rLnhtbC5yZWxzUEsBAhQAFAAIAAgAAAAAAEX7trLPAAAALgEAABQAAAAAAAAAAAAAAAAAuwMAAHhsL2NoYXJ0cy9jaGFydDEueG1sUEsBAhQAFAAIAAgAAAAAAIxIpFSMAAAAqAAAACIAAAAAAAAAAAAAAAAAzAQAAHhsL2V4dGVybmFsTGlua3MvZXh0ZXJuYWxMaW5rMS54bWxQSwECFAAUAAgACAAAAAAAlqQ7P8kAAAASAQAAJwAAAAAAAAAAAAAAAACoBQAAeGwvcGl2b3RDYWNoZS9waXZvdENhY2hlRGVmaW5pdGlvbjEueG1sUEsBAhQAFAAIAAgAAAAAAMRBsKzdAAAAWQEAABQAAAAAAAAAAAAAAAAAxgYAAHhsL3RhYmxlcy90YWJsZTEueG1sUEsBAhQAFAAIAAgAAAAAANYUmPlLAQAAvAIAAA8AAAAAAAAAAAAAAAAA5QcAAHhsL3dvcmtib29rLnhtbFBLAQIUABQACAAIAAAAAAAKRmFruQAAACYBAAAjAAAAAAAAAAAAAAAAAG0JAAB4bC93b3Jrc2hlZXRzL19yZWxzL3NoZWV0Mi54bWwucmVsc1BLAQIUABQACAAIAAAAAAD2oCrDIwIAABEFAAAYAAAAAAAAAAAAAAAAAHcKAAB4bC93b3Jrc2hlZXRzL3NoZWV0MS54bWxQSwECFAAUAAgACAAAAAAAkMX5NrEBAABoAwAAGAAAAAAAAAAAAAAAAADgDAAAeGwvd29ya3NoZWV0cy9zaGVldDIueG1sUEsBAhQAFAAIAAgAAAAAABrUO6y5AAAA5gAAABgAAAAAAAAAAAAAAAAA1w4AAHhsL3dvcmtzaGVldHMvc2hlZXQzLnhtbFBLBQYAAAAADAAMAEsDAADWDwAAAAA=',
        '2026-02-12', 'Inputs!C4', 3, 21, 13, 13, 8, 12, 0, 'user')
ON CONFLICT (profile_id, reference) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 1, 'unfollowed', 'EXTERNAL-LINK-PART',
       '', '', 0, 1,
       'found in xl/externalLinks/externalLink1.xml, which is not a cell of any sheet',
       'xl/externalLinks/externalLink1.xml',
       'xl/externalLinks/externalLink1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'EXTERNAL-LINK-PART'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 2, 'unfollowed', 'NAME-FORMULA',
       '', '', 0, 1,
       'the name GrowthGuess is defined by an expression, not by a range',
       'Inputs!$C$4*1.1',
       'xl/workbook.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'NAME-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 3, 'unfollowed', 'INDIRECT',
       'Inputs', 'F4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'INDIRECT(',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'INDIRECT'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 4, 'unfollowed', 'ARRAY-FORMULA',
       'Inputs', 'H4', 0, 1,
       'entered over the block H4:H6',
       'SUM($C$4:$C$6)',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'ARRAY-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 5, 'unfollowed', 'DATA-TABLE-FORMULA',
       'Inputs', 'I4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'I4',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'DATA-TABLE-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 6, 'unfollowed', 'EXTERNAL-REF',
       'Inputs', 'K4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       '[1]Prices!$A$1',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'EXTERNAL-REF'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 7, 'unfollowed', 'THREE-D-REF',
       'Inputs', 'L4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'Inputs:Summary!A1',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'THREE-D-REF'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 8, 'unfollowed', 'TABLE-REF',
       'Inputs', 'M4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'Table1[Amount]',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'TABLE-REF'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 9, 'unfollowed', 'SPILL-REF',
       'Inputs', 'N4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'Q4#',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'SPILL-REF'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 10, 'unfollowed', 'LET-FORMULA',
       'Inputs', 'O4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       '_xlfn.LET(',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'LET-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 11, 'unfollowed', 'LAMBDA-FORMULA',
       'Inputs', 'P4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       '_xlfn.LAMBDA(',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'LAMBDA-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 12, 'unfollowed', 'NAME-FORMULA',
       'Inputs', 'S4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'GrowthGuess',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'NAME-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 13, 'unfollowed', 'OFFSET',
       'Inputs', 'G4', 0, 0,
       'this cell is in the answer already, through a reference that was followed, so this construct cannot be hiding it',
       'OFFSET(',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'OFFSET'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 14, 'downstream', 'CELL-FORMULA',
       'Inputs', 'D4', 1, 0,
       'reads Inputs!C4, which covers C4',
       'C4*2',
       'xl/worksheets/sheet1.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'CELL-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 15, 'downstream', 'SHARED-MASTER',
       'Inputs', 'E4', 1, 0,
       'reads Inputs!C4, which covers C4',
       '$C$4*2',
       'xl/worksheets/sheet1.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'SHARED-MASTER'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 16, 'downstream', 'CELL-FORMULA',
       'Inputs', 'G4', 1, 0,
       'reads Inputs!C4, which covers C4; something else in this formula was not followed',
       'OFFSET($C$4,0,0)',
       'xl/worksheets/sheet1.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'CELL-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 17, 'downstream', 'CELL-FORMULA',
       'Inputs', 'R4', 1, 0,
       'reads Inputs!C4, which covers C4',
       'BaseInput+1',
       'xl/worksheets/sheet1.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'CELL-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 18, 'downstream', 'SHARED-SIBLING',
       'Inputs', 'E5', 1, 0,
       'reads Inputs!C4, which covers C4; the formula shown is derived from the shared group''s master at E4',
       '$C$4*2',
       'xl/worksheets/sheet1.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'SHARED-SIBLING'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 19, 'downstream', 'SHARED-SIBLING',
       'Inputs', 'E6', 1, 0,
       'reads Inputs!C4, which covers C4; the formula shown is derived from the shared group''s master at E4',
       '$C$4*2',
       'xl/worksheets/sheet1.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'SHARED-SIBLING'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 20, 'downstream', 'SHARED-SIBLING',
       'Inputs', 'E7', 1, 0,
       'reads Inputs!C4, which covers C4; the formula shown is derived from the shared group''s master at E4',
       '$C$4*2',
       'xl/worksheets/sheet1.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'SHARED-SIBLING'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 21, 'downstream', 'CELL-FORMULA',
       'Model', 'A2', 1, 0,
       'reads Inputs!C4, which covers C4',
       'Inputs!C4+Inputs!D4',
       'xl/worksheets/sheet2.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'CELL-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 22, 'downstream', 'CELL-FORMULA',
       'Model', 'A3', 1, 0,
       'reads Inputs!C:C, which covers C4',
       'SUM(Inputs!C:C)',
       'xl/worksheets/sheet2.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'CELL-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 23, 'downstream', 'CELL-FORMULA',
       'Model', 'A5', 1, 0,
       'reads Inputs!C4, which covers C4',
       'IF(Inputs!C4<100,1,0)',
       'xl/worksheets/sheet2.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'CELL-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 24, 'downstream', 'CELL-FORMULA',
       'Inputs', 'D5', 2, 0,
       'reads Inputs!D4, which covers D4',
       'D4+1',
       'xl/worksheets/sheet1.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'CELL-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 25, 'downstream', 'CELL-FORMULA',
       'Model', 'A4', 2, 0,
       'reads Model!A2, which covers A2',
       'A2*2',
       'xl/worksheets/sheet2.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'CELL-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 26, 'downstream', 'CELL-FORMULA',
       'Summary', 'B2', 2, 0,
       'reads Model!A2, which covers A2',
       'Model!A2*3',
       'xl/worksheets/sheet3.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'CELL-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 27, 'terminal', 'CHART-SERIES',
       'Summary', 'B2:B5', 2, 0,
       'series in chart1.xml covers B2, which is in the answer',
       'Summary!$B$2:$B$5',
       'xl/charts/chart1.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'CHART-SERIES'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 28, 'terminal', 'CONDITIONAL-FORMAT',
       'Model', 'A2:A5', 1, 0,
       'conditional format on Model covers A2, which is in the answer',
       'sqref="A2:A5"',
       'xl/worksheets/sheet2.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'CONDITIONAL-FORMAT'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 29, 'terminal', 'DATA-VALIDATION',
       'Model', 'A2', 1, 0,
       'validation rule on Model covers A2, which is in the answer',
       'sqref="A2"',
       'xl/worksheets/sheet2.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'DATA-VALIDATION'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 30, 'terminal', 'NAME-RANGE-TARGET',
       'Inputs', 'C4', 0, 0,
       'BaseInput covers C4, which is in the answer',
       'Inputs!$C$4',
       'xl/workbook.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'NAME-RANGE-TARGET'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 31, 'terminal', 'PIVOT-SOURCE',
       'Model', 'A1:D20', 1, 0,
       'pivot source in pivotCacheDefinition1.xml covers A2, which is in the answer',
       'ref="A1:D20" sheet="Model"',
       'xl/pivotCache/pivotCacheDefinition1.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'PIVOT-SOURCE'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 32, 'terminal', 'PRINT-AREA',
       'Summary', 'A1:D10', 2, 0,
       '_xlnm.Print_Area on Summary covers B2, which is in the answer',
       'Summary!$A$1:$D$10',
       'xl/workbook.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'PRINT-AREA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 33, 'terminal', 'PRINT-TITLES',
       'Model', 'A:A', 1, 0,
       '_xlnm.Print_Titles on Model covers A2, which is in the answer',
       'Model!$A:$A',
       'xl/workbook.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'PRINT-TITLES'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 34, 'terminal', 'TABLE-RANGE',
       'Model', 'A2:B6', 1, 0,
       'Table1 covers A2, which is in the answer',
       'ref="A2:B6"',
       'xl/tables/table1.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND cr.profile_id = 1 AND cr.code = 'TABLE-RANGE'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_run (profile_id, reference, title, workbook_name, workbook_b64,
                       traced_on, selection_text, sheet_count, formula_count,
                       downstream_count, unfollowed_count, terminal_count,
                       hidden_count, complete, source)
VALUES (1, 'DEMO-0002', 'Sample: a cell no formula reads', 'sample-model.xlsx',
        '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',
        '2026-02-11', 'Summary!D9', 3, 21, 0, 13, 1, 13, 0, 'user')
ON CONFLICT (profile_id, reference) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 1, 'unfollowed', 'EXTERNAL-LINK-PART',
       '', '', 0, 1,
       'found in xl/externalLinks/externalLink1.xml, which is not a cell of any sheet',
       'xl/externalLinks/externalLink1.xml',
       'xl/externalLinks/externalLink1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'EXTERNAL-LINK-PART'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 2, 'unfollowed', 'NAME-FORMULA',
       '', '', 0, 1,
       'the name GrowthGuess is defined by an expression, not by a range',
       'Inputs!$C$4*1.1',
       'xl/workbook.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'NAME-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 3, 'unfollowed', 'INDIRECT',
       'Inputs', 'F4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'INDIRECT(',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'INDIRECT'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 4, 'unfollowed', 'OFFSET',
       'Inputs', 'G4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'OFFSET(',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'OFFSET'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 5, 'unfollowed', 'ARRAY-FORMULA',
       'Inputs', 'H4', 0, 1,
       'entered over the block H4:H6',
       'SUM($C$4:$C$6)',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'ARRAY-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 6, 'unfollowed', 'DATA-TABLE-FORMULA',
       'Inputs', 'I4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'I4',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'DATA-TABLE-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 7, 'unfollowed', 'EXTERNAL-REF',
       'Inputs', 'K4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       '[1]Prices!$A$1',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'EXTERNAL-REF'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 8, 'unfollowed', 'THREE-D-REF',
       'Inputs', 'L4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'Inputs:Summary!A1',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'THREE-D-REF'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 9, 'unfollowed', 'TABLE-REF',
       'Inputs', 'M4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'Table1[Amount]',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'TABLE-REF'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 10, 'unfollowed', 'SPILL-REF',
       'Inputs', 'N4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'Q4#',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'SPILL-REF'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 11, 'unfollowed', 'LET-FORMULA',
       'Inputs', 'O4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       '_xlfn.LET(',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'LET-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 12, 'unfollowed', 'LAMBDA-FORMULA',
       'Inputs', 'P4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       '_xlfn.LAMBDA(',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'LAMBDA-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 13, 'unfollowed', 'NAME-FORMULA',
       'Inputs', 'S4', 0, 1,
       'this cell is not in the answer, so if what this construct reads points at your selection, this cell and everything downstream of it is missing',
       'GrowthGuess',
       'xl/worksheets/sheet1.xml', 1, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'NAME-FORMULA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;

INSERT INTO trace_finding (profile_id, trace_id, finding_no, kind, construct_code,
                           sheet_name, cell_ref, depth, hidden, detail, evidence, part,
                           tier, construct_title, leaves_open, guidance)
SELECT 1, r.id, 14, 'terminal', 'PRINT-AREA',
       'Summary', 'A1:D10', 0, 0,
       '_xlnm.Print_Area on Summary covers D9, which is in the answer',
       'Summary!$A$1:$D$10',
       'xl/workbook.xml', 4, cr.title, cr.leaves_open, cr.guidance
  FROM trace_run r, construct_rule cr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND cr.profile_id = 1 AND cr.code = 'PRINT-AREA'
ON CONFLICT (profile_id, trace_id, finding_no) DO NOTHING;
